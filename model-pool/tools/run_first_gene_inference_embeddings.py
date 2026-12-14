#!/usr/bin/env -S uv run --no-cache --script
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
import argparse
import datetime as dt
import http.client
import json
import math
import os
import re
import socket
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
# Runtime loaders resolve a relative pool persona path under common/etc/.
PERSONA_ROOT = ROOT.parent / "common" / "etc"
sys.path.insert(0, str(Path(__file__).resolve().parent))

from run_eval import (  # noqa: E402
    BUDGET_EXIT_CODE,
    MAX_OUTPUT_TOKENS,
    OpenRouterBudgetError,
    OpenRouterHTTPError,
    attach_openrouter_error_meta,
    attach_request_spec_meta,
    classify_error,
    hydrate_posthoc_generation_metadata,
    load_openrouter_key,
    model_spec_from_object,
    openrouter_request,
    response_meta,
)

REQUEST_PARAMETER_KEYS = ("max_tokens",)


def utc_now() -> str:
    return dt.datetime.now(dt.UTC).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def display_path(path: Path) -> str:
    if path.is_relative_to(ROOT):
        return str(path.relative_to(ROOT))
    return str(path)


def load_jsonl(path: Path) -> list[dict]:
    with path.open() as handle:
        return [json.loads(line) for line in handle if line.strip()]


def load_openai_key() -> str | None:
    if os.environ.get("OPENAI_API_KEY"):
        return os.environ["OPENAI_API_KEY"]
    candidates = [ROOT / "secrets" / "openai.api.txt"]
    patterns = [
        re.compile(r"^\s*export\s+OPENAI_API_KEY\s*=\s*['\"]?([^'\"\s]+)", re.M),
        re.compile(r"^\s*OPENAI_API_KEY\s*[:=]\s*['\"]?([^'\"\s]+)", re.M),
        re.compile(r"^\s*openai[^:=]*[:=]\s*['\"]?([^'\"\s]+)", re.I | re.M),
    ]
    for path in candidates:
        try:
            text = path.read_text()
        except FileNotFoundError:
            continue
        for pattern in patterns:
            match = pattern.search(text)
            if match:
                return match.group(1).strip()
    return None


def provider_request_from_variant(row: dict) -> dict:
    provider = {
        "only": [row["endpoint_tag"]],
        "allow_fallbacks": False,
        "require_parameters": True,
    }
    quantization = str(row.get("quantization") or "").lower()
    if quantization and quantization != "unknown":
        provider["quantizations"] = [quantization]
    return provider


def request_params_from_variant(row: dict, requested: dict) -> tuple[dict, dict]:
    supported = row.get("supported_parameters")
    if not isinstance(supported, list):
        return dict(requested), {}
    supported_set = {str(value).strip() for value in supported if str(value).strip()}
    effective = {key: value for key, value in requested.items() if key in supported_set}
    omitted = {key: value for key, value in requested.items() if key not in supported_set}
    return effective, omitted


def spec_from_variant(row: dict) -> dict:
    obj = dict(row)
    obj["provider"] = provider_request_from_variant(row)
    obj["headers"] = {"X-OpenRouter-Experimental-Metadata": "enabled"}
    return model_spec_from_object(obj, f"variants/filtered-20260529/endpoint_variants.jsonl:{row.get('combined_index')}")


def chat_payload(spec: dict, persona: str, gene: str, request_params: dict) -> dict:
    payload = {
        "model": spec["openrouter_model_id"],
        "messages": [
            {"role": "system", "content": persona},
            {"role": "user", "content": gene},
        ],
    }
    for key in REQUEST_PARAMETER_KEYS:
        if key in request_params:
            payload[key] = request_params[key]
    if spec.get("provider"):
        payload["provider"] = spec["provider"]
    return payload


def openrouter_completion_once(spec: dict, persona: str, gene: str, request_params: dict, timeout: int) -> tuple[str, dict]:
    payload = chat_payload(spec, persona, gene, request_params)
    started = time.time()
    body = openrouter_request(payload, timeout, spec.get("headers"))
    text, meta, _ = response_meta(body, started)
    meta = attach_request_spec_meta(meta, {**spec, "request": request_params}, timeout)
    return text or "", meta


def retry_after_seconds(exc: Exception) -> float | None:
    if isinstance(exc, OpenRouterHTTPError):
        return exc.retry_after_seconds
    return None


def retryable_completion_error(exc: Exception) -> bool:
    if isinstance(exc, OpenRouterBudgetError):
        return False
    if isinstance(exc, OpenRouterHTTPError) and exc.status_code >= 500:
        return False
    error_type = classify_error(exc)
    if error_type in {"rate_limit", "timeout"}:
        return True
    if isinstance(exc, (http.client.IncompleteRead, http.client.RemoteDisconnected, urllib.error.URLError, socket.timeout)):
        return True
    text = str(exc).lower()
    transient_fragments = [
        "incompleteread",
        "remote end closed",
        "connection reset",
    ]
    return any(fragment in text for fragment in transient_fragments)


def openrouter_completion(
    spec: dict,
    persona: str,
    gene: str,
    request_params: dict,
    timeout: int,
    attempts: int,
    retry_sleep: float,
) -> tuple[str, dict]:
    errors: list[dict] = []
    for attempt in range(1, attempts + 1):
        try:
            text, metadata = openrouter_completion_once(spec, persona, gene, request_params, timeout)
        except Exception as exc:
            errors.append(
                {
                    "attempt": attempt,
                    "error_type": classify_error(exc),
                    "error_message": str(exc),
                }
            )
            if attempt >= attempts or not retryable_completion_error(exc):
                raise
            sleep_seconds = retry_after_seconds(exc)
            if sleep_seconds is None:
                sleep_seconds = retry_sleep
            time.sleep(max(0.0, sleep_seconds))
            continue
        metadata["completion_attempt_count"] = attempt
        if errors:
            metadata["completion_retry_errors"] = errors
        return text, metadata
    raise RuntimeError("completion retry loop exited without a result")


def embedding_request(text: str, model: str, timeout: int) -> tuple[list[float], dict]:
    key = load_openai_key()
    if not key:
        raise RuntimeError("OPENAI_API_KEY not found in environment or secrets/openai.api.txt")
    body = json.dumps({"model": model, "input": text}).encode()
    request = urllib.request.Request(
        "https://api.openai.com/v1/embeddings",
        data=body,
        headers={"Authorization": f"Bearer {key}", "Content-Type": "application/json"},
        method="POST",
    )
    started = time.time()
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            raw = json.loads(response.read().decode())
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode(errors="replace")[:2000]
        raise RuntimeError(f"OpenAI embeddings HTTP {exc.code}: {detail}") from exc
    data = raw.get("data")
    if not isinstance(data, list) or not data or not isinstance(data[0].get("embedding"), list):
        raise RuntimeError("OpenAI embeddings response missing embedding vector")
    meta = {
        "embedding_model": raw.get("model", model),
        "embedding_usage": raw.get("usage"),
        "embedding_elapsed_ms": round((time.time() - started) * 1000),
        "raw_embedding_response": {k: v for k, v in raw.items() if k != "data"},
    }
    return data[0]["embedding"], meta


def error_row(base: dict, status: str, exc: Exception) -> dict:
    meta = {
        "error_type": classify_error(exc),
        "error_message": str(exc),
    }
    attach_openrouter_error_meta(meta, exc)
    return {**base, "status": status, "response_text": "", "embedding": None, "metadata": meta}


def sample_record(base: dict, spec: dict, persona: str, gene: str, request_params: dict, args: argparse.Namespace) -> dict:
    try:
        response_text, metadata = openrouter_completion(
            spec,
            persona,
            gene,
            request_params,
            args.timeout,
            args.completion_attempts,
            args.retry_sleep,
        )
    except OpenRouterBudgetError:
        raise
    except Exception as exc:
        return error_row(base, "completion_error", exc)
    if not response_text.strip():
        # A reasoning model can spend the whole token limit before writing text.
        # The embedding of an empty string says nothing about the model.
        metadata["error_type"] = "empty_response"
        metadata["error_message"] = f"reply has no text (finish_reason {metadata.get('finish_reason')})"
        return {**base, "status": "completion_error", "response_text": "", "embedding": None, "metadata": metadata}
    try:
        embedding, embedding_meta = embedding_request(response_text, args.embedding_model, args.timeout)
    except Exception as exc:
        metadata["embedding_error_type"] = classify_error(exc)
        metadata["embedding_error_message"] = str(exc)
        return {**base, "status": "embedding_error", "response_text": response_text, "embedding": None, "metadata": metadata}
    metadata.update(embedding_meta)
    return {**base, "status": "ok", "response_text": response_text, "embedding": embedding, "metadata": metadata}


def completion_cost(metadata: dict) -> float | None:
    value = metadata.get("cost")
    try:
        cost = float(value)
    except (TypeError, ValueError):
        return None
    if not math.isfinite(cost) or cost < 0:
        return None
    return cost


def main() -> int:
    parser = argparse.ArgumentParser(description="Run one sampled gene through filtered variants and embed responses.")
    parser.add_argument("--out", required=True)
    parser.add_argument("--variants", default="variants/filtered-20260529/endpoint_variants.jsonl")
    parser.add_argument("--genes", default="sampled-genes.json")
    parser.add_argument("--persona", default="../common/etc/personas/generic.md")
    parser.add_argument("--persona-record-path", help="Persona path stored in output records; defaults to --persona.")
    parser.add_argument("--samples", type=int, default=3)
    parser.add_argument("--gene-index", type=int, default=0)
    parser.add_argument("--timeout", type=int, default=120)
    parser.add_argument("--embedding-model", default="text-embedding-3-small")
    parser.add_argument("--max-tokens", type=int, default=MAX_OUTPUT_TOKENS)
    parser.add_argument("--completion-attempts", type=int, default=3)
    parser.add_argument("--retry-sleep", type=float, default=2.0)
    parser.add_argument("--allow-record-errors", action="store_true")
    args = parser.parse_args()

    persona_record_path = args.persona_record_path
    if persona_record_path is not None:
        persona_record_path = persona_record_path.strip()
        if not persona_record_path:
            raise RuntimeError("--persona-record-path must not be empty")
    persona_path = ROOT / args.persona
    if persona_record_path is not None and not Path(persona_record_path).is_absolute():
        recorded = PERSONA_ROOT / persona_record_path
        if recorded.resolve() != persona_path.resolve():
            raise RuntimeError(
                f"--persona-record-path {persona_record_path} names {recorded}, which is not the --persona file {persona_path}"
            )
    if not load_openrouter_key():
        raise RuntimeError("OPENROUTER_API_KEY not found in environment or secrets/openrouter.api.txt")
    if not load_openai_key():
        raise RuntimeError("OPENAI_API_KEY not found in environment or secrets/openai.api.txt")
    if args.completion_attempts < 1:
        raise RuntimeError("--completion-attempts must be positive")
    if args.retry_sleep < 0:
        raise RuntimeError("--retry-sleep cannot be negative")

    variants_path = ROOT / args.variants
    genes_path = ROOT / args.genes
    if persona_record_path is None:
        persona_record_path = display_path(persona_path)
    out = Path(args.out)
    if not out.is_absolute():
        out = ROOT / out
    if out.exists() and (not out.is_dir() or any(out.iterdir())):
        raise RuntimeError(f"{display_path(out)} must be absent or an empty directory")
    out.mkdir(parents=True, exist_ok=True)

    genes = json.loads(genes_path.read_text())
    if not isinstance(genes, list) or not genes:
        raise RuntimeError(f"{genes_path}: expected a non-empty JSON array")
    if args.gene_index < 0 or args.gene_index >= len(genes):
        raise RuntimeError(f"--gene-index {args.gene_index} is outside sampled gene range 0..{len(genes) - 1}")
    gene = genes[args.gene_index]
    if not isinstance(gene, str) or not gene.strip():
        raise RuntimeError(f"{genes_path}: first gene is not a non-empty string")
    gene = gene.strip()
    persona = persona_path.read_text().strip()
    variants = load_jsonl(variants_path)
    if not variants:
        raise RuntimeError(f"{variants_path}: no variants found")

    requested_params = {"max_tokens": args.max_tokens}
    expected = len(variants) * args.samples
    records_path = out / "records.jsonl"
    summary_path = out / "summary.json"
    started_at = utc_now()
    print(json.dumps({"event": "started", "expected": expected, "out": str(out)}, sort_keys=True), flush=True)

    rows: list[dict] = []
    observed_completion_cost = 0.0
    completion_cost_observations = 0
    budget_error: OpenRouterBudgetError | None = None
    with records_path.open("w") as handle:
        completed = 0
        for variant_order, row in enumerate(variants, 1):
            spec = spec_from_variant(row)
            request_params, omitted_request_params = request_params_from_variant(row, requested_params)
            for sample_index in range(1, args.samples + 1):
                base = {
                    "created_at": utc_now(),
                    "gene_index": args.gene_index,
                    "gene": gene,
                    "persona_id": "generic",
                    "persona_path": persona_record_path,
                    "variant_order": variant_order,
                    "combined_index": row.get("combined_index"),
                    "endpoint_variant_id": row.get("endpoint_variant_id"),
                    "openrouter_model_id": row.get("openrouter_model_id"),
                    "provider_name": row.get("provider_name"),
                    "endpoint_tag": row.get("endpoint_tag"),
                    "quantization": row.get("quantization"),
                    "sample_index": sample_index,
                    "request_parameters": request_params,
                    "requested_request_parameters": requested_params,
                    "omitted_request_parameters": omitted_request_params,
                    "embedding_model": args.embedding_model,
                }
                try:
                    record = sample_record(base, spec, persona, gene, request_params, args)
                except OpenRouterBudgetError as exc:
                    budget_error = exc
                    break
                rows.append(record)
                cost = completion_cost(record["metadata"])
                if cost is not None:
                    observed_completion_cost += cost
                    completion_cost_observations += 1
                handle.write(json.dumps(record, ensure_ascii=False) + "\n")
                handle.flush()
                completed += 1
                print(
                    json.dumps(
                        {
                            "event": "progress",
                            "completed": completed,
                            "expected": expected,
                            "combined_index": row.get("combined_index"),
                            "sample_index": sample_index,
                            "status": record["status"],
                            "observed_completion_cost": observed_completion_cost,
                            "completion_cost_observations": completion_cost_observations,
                        },
                        sort_keys=True,
                    ),
                    flush=True,
                )
            if budget_error is not None:
                break

    hydrate_posthoc_generation_metadata(rows, args.timeout)
    costs = [cost for row in rows if (cost := completion_cost(row["metadata"])) is not None]
    with records_path.open("w") as handle:
        for row in rows:
            handle.write(json.dumps(row, ensure_ascii=False) + "\n")

    counts: dict[str, int] = {}
    for row in rows:
        counts[row["status"]] = counts.get(row["status"], 0) + 1
    summary = {
        "started_at": started_at,
        "finished_at": utc_now(),
        "gene_index": args.gene_index,
        "gene": gene,
        "persona_path": persona_record_path,
        "variants_path": display_path(variants_path),
        "variant_count": len(variants),
        "samples_per_variant": args.samples,
        "expected_records": expected,
        "requested_request_parameters": requested_params,
        "embedding_model": args.embedding_model,
        "completion_attempts": args.completion_attempts,
        "retry_sleep_seconds": args.retry_sleep,
        "allow_record_errors": args.allow_record_errors,
        "records_path": display_path(records_path),
        "records_written": len(rows),
        "status_counts": counts,
        "completion_error_count": counts.get("completion_error", 0),
        "embedding_error_count": counts.get("embedding_error", 0),
        "embedding_count": sum(1 for row in rows if isinstance(row.get("embedding"), list)),
        "observed_completion_cost": sum(costs),
        "completion_cost_observations": len(costs),
        "budget_stopped": budget_error is not None,
    }
    summary_path.write_text(json.dumps(summary, indent=2) + "\n")
    if budget_error is not None:
        print(json.dumps({"event": "budget_stop", "records_written": len(rows), "error": str(budget_error)}, sort_keys=True), flush=True)
        return BUDGET_EXIT_CODE
    print(json.dumps({"event": "finished", "summary": summary}, sort_keys=True), flush=True)
    if summary["records_written"] != expected:
        return 1
    if args.allow_record_errors:
        return 0
    return 1 if summary["completion_error_count"] or summary["embedding_error_count"] or summary["embedding_count"] != expected else 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except BrokenPipeError:
        raise SystemExit(1)
    except (TimeoutError, socket.timeout):
        raise
