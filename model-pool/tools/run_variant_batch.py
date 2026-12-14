#!/usr/bin/env -S uv run --no-cache --script
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
import argparse
import csv
import datetime as dt
import json
import os
import re
import signal
import subprocess
import sys
import time
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(Path(__file__).resolve().parent))

from run_eval import BUDGET_EXIT_CODE  # noqa: E402

TIMEOUT_EXIT_CODE = 124

# The evaluator sends max_tokens in every request and tools and tool_choice in
# tool rounds, all with provider.require_parameters, so OpenRouter rejects an
# endpoint that does not list one of them.
REQUIRED_PARAMETERS = ("max_tokens", "tools", "tool_choice")

OPERATIONAL_METRICS = (
    "provider_error_count",
    "timeout_count",
    "context_limit_error_count",
    "schema_violation_count",
    "tool_call_failure_count",
    "malformed_json_count",
    "invalid_vote_count",
    "disallowed_tool_call_count",
    "missing_required_tool_call_count",
)

DIMENSION_RATES = {
    "schema_valid_rate": "schema_valid",
    "instruction_valid_rate": "instruction_valid",
    "tool_valid_rate": "tool_valid",
}


@dataclass(frozen=True)
class CommandResult:
    exit_code: int
    status: str
    timeout_kind: str | None
    elapsed_seconds: float


def safe_part(value: object) -> str:
    text = str(value or "unknown").lower()
    text = re.sub(r"[^a-z0-9._-]+", "-", text)
    text = re.sub(r"-+", "-", text).strip("-")
    return text[:80] or "unknown"


def display_path(path: Path) -> str:
    if path.is_relative_to(ROOT):
        return str(path.relative_to(ROOT))
    return str(path)


def load_jsonl(path: Path) -> list[dict]:
    rows = []
    for line in path.read_text().splitlines():
        if line.strip():
            rows.append(json.loads(line))
    return rows


def line_count(path: Path) -> int:
    try:
        with path.open() as f:
            return sum(1 for _ in f)
    except FileNotFoundError:
        return 0


def file_size(path: Path) -> int:
    try:
        return path.stat().st_size
    except FileNotFoundError:
        return 0


def tail_lines(path: Path, limit: int) -> list[str]:
    try:
        return path.read_text(encoding="utf-8", errors="replace").splitlines()[-limit:]
    except FileNotFoundError:
        return []


def load_items(path: Path) -> list[dict]:
    return load_jsonl(path)


def send_event(kind: str, **data: object) -> None:
    payload = {
        "at": dt.datetime.now(dt.UTC).isoformat(),
        "kind": kind,
        **data,
    }
    print(json.dumps(payload, sort_keys=True), flush=True)


def summarize_variant(run_dir: Path) -> dict:
    scores_path = run_dir / "scores.json"
    raw_path = run_dir / "raw_results.jsonl"
    out = {"result_rows": line_count(raw_path)}
    if scores_path.exists():
        data = json.loads(scores_path.read_text())
        summary = data.get("summary") or {}
        if summary:
            model, model_summary = next(iter(summary.items()))
            ops = model_summary.get("operational_metrics") or {}
            dimensions = model_summary.get("dimensions") or {}
            out.update(
                {
                    "model": model,
                    "completed_count": ops.get("completed_count"),
                    "deliberation_score": model_summary.get("deliberation_score"),
                    "cost": ops.get("cost"),
                }
            )
            out.update({key: ops.get(key) for key in OPERATIONAL_METRICS})
            out.update({rate: dimensions.get(dimension) for rate, dimension in DIMENSION_RATES.items()})
    return out


def variant_combined_index(spec: dict, fallback: int) -> int:
    value = spec.get("combined_index")
    if value in (None, ""):
        return fallback
    return int(value)


def precheck_reasons(spec: dict) -> list[str]:
    reasons: list[str] = []
    if spec.get("exact_route_ambiguous") is True:
        reasons.append("exact_route_ambiguous")
    if not str(spec.get("openrouter_model_id") or "").strip():
        reasons.append("missing_openrouter_model_id")
    if not str(spec.get("endpoint_tag") or spec.get("provider_name") or "").strip():
        reasons.append("missing_provider_route")
    input_modalities = spec.get("input_modalities")
    if isinstance(input_modalities, list) and "text" not in {
        str(value).strip().lower() for value in input_modalities
    }:
        reasons.append("text_input_unsupported")
    output_modalities = spec.get("output_modalities")
    if isinstance(output_modalities, list) and "text" not in {
        str(value).strip().lower() for value in output_modalities
    }:
        reasons.append("text_output_unsupported")
    supported_parameters = spec.get("supported_parameters")
    if isinstance(supported_parameters, list):
        supported = {str(value).strip().lower() for value in supported_parameters}
        reasons.extend(f"{name}_unsupported" for name in REQUIRED_PARAMETERS if name not in supported)
    return reasons


def eval_command(
    *,
    questions_path: Path,
    prompt: str,
    spec_path: Path,
    variant_dir: Path,
    trials: int,
    timeout: int,
    tool_mode: str,
    stop_after_provider_errors: int | None = None,
) -> list[str]:
    cmd = [
        "uv",
        "run",
        "--no-cache",
        "tools/run_eval.py",
        "--questions",
        display_path(questions_path),
        "--prompt",
        prompt,
        "--model-spec",
        display_path(spec_path),
        "--out",
        display_path(variant_dir),
        "--trials",
        str(trials),
        "--timeout",
        str(timeout),
        "--tool-mode",
        tool_mode,
    ]
    if stop_after_provider_errors is not None:
        cmd.extend(["--stop-after-provider-errors", str(stop_after_provider_errors)])
    return cmd


def exit_code_value(row: dict) -> int | None:
    value = row.get("run_exit_code")
    if value in (None, ""):
        return None
    return int(value)


def row_timed_out(row: dict) -> bool:
    return row.get("variant_status") == "timed_out" or bool(row.get("timeout_kind")) or exit_code_value(row) == TIMEOUT_EXIT_CODE


def row_score_failed(row: dict) -> bool:
    return row.get("variant_status") == "score_failed"


def row_command_failed(row: dict) -> bool:
    if row.get("variant_status") == "precheck_rejected":
        return False
    if row.get("variant_status") == "command_failed":
        return True
    code = exit_code_value(row)
    if code in (None, 0, TIMEOUT_EXIT_CODE):
        return False
    return not row_score_failed(row)


def observed_cost(rows: list[dict]) -> tuple[float, int]:
    total = 0.0
    count = 0
    for row in rows:
        value = row.get("cost")
        if value in (None, "") or isinstance(value, bool):
            continue
        try:
            cost = float(value)
        except (TypeError, ValueError):
            continue
        if cost < 0:
            continue
        total += cost
        count += 1
    return total, count


def terminate_process(proc: subprocess.Popen, grace_seconds: int = 10) -> int:
    if proc.poll() is not None:
        return int(proc.returncode)
    try:
        os.killpg(proc.pid, signal.SIGTERM)
    except ProcessLookupError:
        pass
    try:
        return int(proc.wait(timeout=grace_seconds))
    except subprocess.TimeoutExpired:
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        return int(proc.wait())


def run_command(
    cmd: list[str],
    cwd: Path,
    raw_path: Path,
    log_path: Path,
    expected_rows: int,
    variant_label: str,
    completed_variants: int,
    total_variants: int,
    no_progress_timeout: int,
    variant_timeout: int,
) -> CommandResult:
    started = time.monotonic()
    last_report = started
    last_activity = started
    last_rows = line_count(raw_path)
    last_log_size = file_size(log_path)
    log_path.parent.mkdir(parents=True, exist_ok=True)
    log_handle = log_path.open("w", encoding="utf-8")
    proc: subprocess.Popen | None = None
    try:
        proc = subprocess.Popen(
            cmd,
            cwd=cwd,
            stdout=log_handle,
            stderr=subprocess.STDOUT,
            text=True,
            start_new_session=True,
        )
        while True:
            code = proc.poll()
            now = time.monotonic()
            rows = line_count(raw_path)
            log_size = file_size(log_path)
            if rows != last_rows or log_size != last_log_size:
                last_activity = now
                last_rows = rows
                last_log_size = log_size

            if code is not None:
                elapsed = round(now - started, 1)
                if code != 0:
                    send_event(
                        "command_failed",
                        completed_variants=completed_variants,
                        total_variants=total_variants,
                        current_variant=variant_label,
                        exit_code=code,
                        result_rows=rows,
                        expected_rows=expected_rows,
                        elapsed_seconds=elapsed,
                        log_path=display_path(log_path),
                        tail=tail_lines(log_path, 8),
                    )
                    return CommandResult(int(code), "command_failed", None, elapsed)
                return CommandResult(0, "finished", None, elapsed)

            elapsed_seconds = now - started
            seconds_since_progress = now - last_activity
            if elapsed_seconds >= variant_timeout:
                terminate_process(proc)
                elapsed = round(elapsed_seconds, 1)
                send_event(
                    "variant_timed_out",
                    completed_variants=completed_variants,
                    total_variants=total_variants,
                    current_variant=variant_label,
                    timeout_kind="variant",
                    timeout_seconds=variant_timeout,
                    result_rows=rows,
                    expected_rows=expected_rows,
                    elapsed_seconds=elapsed,
                    seconds_since_progress=round(seconds_since_progress, 1),
                    log_path=display_path(log_path),
                    tail=tail_lines(log_path, 8),
                )
                return CommandResult(TIMEOUT_EXIT_CODE, "timed_out", "variant", elapsed)

            if seconds_since_progress >= no_progress_timeout:
                terminate_process(proc)
                elapsed = round(elapsed_seconds, 1)
                send_event(
                    "variant_timed_out",
                    completed_variants=completed_variants,
                    total_variants=total_variants,
                    current_variant=variant_label,
                    timeout_kind="no_progress",
                    timeout_seconds=no_progress_timeout,
                    result_rows=rows,
                    expected_rows=expected_rows,
                    elapsed_seconds=elapsed,
                    seconds_since_progress=round(seconds_since_progress, 1),
                    log_path=display_path(log_path),
                    tail=tail_lines(log_path, 8),
                )
                return CommandResult(TIMEOUT_EXIT_CODE, "timed_out", "no_progress", elapsed)

            if now - last_report >= 60:
                last_report = now
                send_event(
                    "variant_in_progress",
                    completed_variants=completed_variants,
                    total_variants=total_variants,
                    current_variant=variant_label,
                    result_rows=rows,
                    expected_rows=expected_rows,
                    elapsed_seconds=round(now - started, 1),
                    seconds_since_progress=round(seconds_since_progress, 1),
                )
            time.sleep(2)
    finally:
        if proc is not None and proc.poll() is None:
            terminate_process(proc)
        log_handle.close()


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    ap = argparse.ArgumentParser(description="Run adj model-pool evals over OpenRouter endpoint variants one variant at a time.")
    ap.add_argument("--variants", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--questions", default="sets/core20/questions.jsonl")
    ap.add_argument("--prompt", default="prompts/juror-single.md", help="Prompt file passed to run_eval.py. Relative paths resolve from model-pool/.")
    ap.add_argument("--trials", type=int, default=3)
    ap.add_argument("--timeout", type=int, default=90)
    ap.add_argument("--tool-mode", choices=["context", "function"], default="function")
    ap.add_argument("--no-progress-timeout", type=int)
    ap.add_argument("--variant-timeout", type=int)
    ap.add_argument("--stop-after-provider-errors", type=int, help="Passed to run_eval.py: stop testing a variant after this many provider errors.")
    return ap.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)

    variants_path = Path(args.variants)
    if not variants_path.is_absolute():
        variants_path = ROOT / variants_path
    out_dir = Path(args.out)
    if not out_dir.is_absolute():
        out_dir = ROOT / out_dir
    if out_dir.exists() and (not out_dir.is_dir() or any(out_dir.iterdir())):
        raise SystemExit(f"{display_path(out_dir)} must be absent or an empty directory")
    questions_path = Path(args.questions)
    if not questions_path.is_absolute():
        questions_path = ROOT / questions_path

    variants = load_jsonl(variants_path)
    items = load_items(questions_path)
    expected_rows = len(items) * args.trials
    if args.timeout < 1:
        raise SystemExit("--timeout must be positive")
    if args.no_progress_timeout is None:
        args.no_progress_timeout = max(args.timeout * 2, 180)
    if args.no_progress_timeout < 1:
        raise SystemExit("--no-progress-timeout must be positive")
    if args.variant_timeout is None:
        args.variant_timeout = max(args.timeout * expected_rows * 2, args.no_progress_timeout)
    if args.variant_timeout < args.no_progress_timeout:
        raise SystemExit("--variant-timeout must be greater than or equal to --no-progress-timeout")
    if args.stop_after_provider_errors is not None and args.stop_after_provider_errors < 1:
        raise SystemExit("--stop-after-provider-errors must be at least 1")
    specs_dir = out_dir / "specs"
    runs_dir = out_dir / "variant-runs"
    out_dir.mkdir(parents=True, exist_ok=True)
    specs_dir.mkdir(parents=True, exist_ok=True)
    runs_dir.mkdir(parents=True, exist_ok=True)

    summary_csv = out_dir / "variant_summary.csv"

    send_event(
        "run_started",
        run_dir=display_path(out_dir),
        total_variants=len(variants),
        expected_rows_per_variant=expected_rows,
        questions=display_path(questions_path),
        prompt=args.prompt,
        tool_mode=args.tool_mode,
        trials=args.trials,
        request_timeout=args.timeout,
        no_progress_timeout=args.no_progress_timeout,
        variant_timeout=args.variant_timeout,
    )

    completed = 0
    succeeded = 0
    failed = 0
    budget_stopped = False
    summaries: list[dict] = []
    for index, spec in enumerate(variants, 1):
        combined_index = variant_combined_index(spec, index)
        provider = spec.get("provider_name") or "unknown-provider"
        tag = spec.get("endpoint_tag") or "unknown-endpoint"
        quant = spec.get("quantization") or "unknown"
        model_id = spec.get("openrouter_model_id") or "unknown-model"
        variant_label = f"{index:02d}/{len(variants)} {model_id} @ {provider} ({tag}, {quant})"

        spec_path = specs_dir / f"{index:02d}-{safe_part(model_id)}-{safe_part(provider)}-{safe_part(tag)}.json"
        spec_path.write_text(json.dumps(spec, indent=2, sort_keys=True) + "\n")
        variant_dir = runs_dir / f"{index:02d}-{safe_part(model_id)}-{safe_part(provider)}-{safe_part(tag)}"
        raw_path = variant_dir / "raw_results.jsonl"
        log_path = variant_dir / "run_eval.log"

        reasons = precheck_reasons(spec)
        if reasons:
            completed += 1
            failed += 1
            summary = {
                "index": index,
                "combined_index": combined_index,
                "openrouter_model_id": model_id,
                "provider_name": provider,
                "endpoint_tag": tag,
                "quantization": quant,
                "variant_run_dir": display_path(variant_dir),
                "run_log": display_path(log_path),
                "run_exit_code": 2,
                "variant_status": "precheck_rejected",
                "precheck_reasons": reasons,
                "timeout_kind": None,
                "elapsed_seconds": 0.0,
                "expected_rows": expected_rows,
            }
            summaries.append(summary)
            cost, cost_count = observed_cost(summaries)
            send_event(
                "variant_finished",
                completed_variants=completed,
                total_variants=len(variants),
                succeeded=succeeded,
                failed=failed,
                observed_cost=cost,
                cost_observation_count=cost_count,
                current_variant=variant_label,
                **summary,
            )
            continue

        send_event(
            "variant_started",
            completed_variants=completed,
            total_variants=len(variants),
            current_variant=variant_label,
            variant_run_dir=display_path(variant_dir),
        )

        cmd = eval_command(
            questions_path=questions_path,
            prompt=args.prompt,
            spec_path=spec_path,
            variant_dir=variant_dir,
            trials=args.trials,
            timeout=args.timeout,
            tool_mode=args.tool_mode,
            stop_after_provider_errors=args.stop_after_provider_errors,
        )
        result = run_command(
            cmd,
            ROOT,
            raw_path,
            log_path,
            expected_rows,
            variant_label,
            completed,
            len(variants),
            args.no_progress_timeout,
            args.variant_timeout,
        )
        code = result.exit_code
        variant_status = result.status
        if code == BUDGET_EXIT_CODE:
            budget_stopped = True
            send_event(
                "budget_stop",
                completed_variants=completed,
                total_variants=len(variants),
                current_variant=variant_label,
                log_path=display_path(log_path),
                tail=tail_lines(log_path, 4),
            )
            break

        if code == 0:
            score_cmd = ["uv", "run", "--no-cache", "tools/score_eval.py", "score", "--run", display_path(variant_dir), "--questions", display_path(questions_path)]
            score = subprocess.run(score_cmd, cwd=ROOT, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if score.returncode != 0:
                failed += 1
                variant_status = "score_failed"
                send_event("score_failed", current_variant=variant_label, exit_code=score.returncode, output=score.stdout[-2000:])
            else:
                succeeded += 1
                variant_status = "scored"
        else:
            failed += 1

        completed += 1
        summary = {
            "index": index,
            "combined_index": combined_index,
            "openrouter_model_id": model_id,
            "provider_name": provider,
            "endpoint_tag": tag,
            "quantization": quant,
            "variant_run_dir": display_path(variant_dir),
            "run_log": display_path(log_path),
            "run_exit_code": code,
            "variant_status": variant_status,
            "timeout_kind": result.timeout_kind,
            "elapsed_seconds": result.elapsed_seconds,
            "expected_rows": expected_rows,
            **summarize_variant(variant_dir),
        }
        summaries.append(summary)
        cost, cost_count = observed_cost(summaries)
        send_event(
            "variant_finished",
            completed_variants=completed,
            total_variants=len(variants),
            succeeded=succeeded,
            failed=failed,
            observed_cost=cost,
            cost_observation_count=cost_count,
            current_variant=variant_label,
            **summary,
        )

    cost, cost_count = observed_cost(summaries)

    if summaries:
        fieldnames = sorted({key for row in summaries for key in row})
        with summary_csv.open("w", newline="") as f:
            writer = csv.DictWriter(f, fieldnames=fieldnames)
            writer.writeheader()
            writer.writerows(summaries)

    final = {
        "finished_at": dt.datetime.now(dt.UTC).isoformat(),
        "run_dir": display_path(out_dir),
        "total_variants": len(variants),
        "completed_variants": completed,
        "succeeded": succeeded,
        "failed": failed,
        "timed_out": sum(1 for row in summaries if row_timed_out(row)),
        "score_failed": sum(1 for row in summaries if row_score_failed(row)),
        "command_failed": sum(1 for row in summaries if row_command_failed(row)),
        "budget_stopped": budget_stopped,
        "prompt": args.prompt,
        "questions": display_path(questions_path),
        "tool_mode": args.tool_mode,
        "trials": args.trials,
        "expected_rows_per_variant": expected_rows,
        "observed_cost": cost,
        "cost_observation_count": cost_count,
        "summary_csv": display_path(summary_csv),
    }
    (out_dir / "summary.json").write_text(json.dumps(final, indent=2, sort_keys=True) + "\n")
    send_event("run_finished", **final)
    if budget_stopped:
        return BUDGET_EXIT_CODE
    return 1 if final["command_failed"] or final["score_failed"] else 0


if __name__ == "__main__":
    raise SystemExit(main())
