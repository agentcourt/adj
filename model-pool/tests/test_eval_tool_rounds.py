import datetime as dt
import email.message
import email.utils
import importlib.util
import http.client
import io
import json
import sys
import tempfile
import unittest
import urllib.error
from pathlib import Path
from unittest import mock


TOOLS = Path(__file__).resolve().parents[1] / "tools"


def load_tool(name: str):
    path = TOOLS / f"{name}.py"
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module


run_eval = load_tool("run_eval")
score_eval = load_tool("score_eval")


def tool_call_response(usage: dict) -> dict:
    return {
        "id": "round-1",
        "model": "example/model",
        "usage": usage,
        "choices": [
            {
                "finish_reason": "tool_calls",
                "message": {
                    "content": "",
                    "tool_calls": [
                        {"id": "call-1", "type": "function", "function": {"name": "list_evidence", "arguments": "{}"}}
                    ],
                },
            }
        ],
    }


class ToolRoundMetadataTests(unittest.TestCase):
    def test_usage_and_cost_include_every_provider_round(self):
        responses = [
            tool_call_response(
                {
                    "prompt_tokens": 10,
                    "completion_tokens": 2,
                    "total_tokens": 12,
                    "cost": 0.01,
                    "prompt_tokens_details": {"cached_tokens": 3},
                    "is_byok": False,
                }
            ),
            {
                "id": "round-2",
                "model": "example/model",
                "usage": {
                    "prompt_tokens": 15,
                    "completion_tokens": 3,
                    "total_tokens": 18,
                    "cost": "0.02",
                    "prompt_tokens_details": {"cached_tokens": 4},
                    "is_byok": False,
                },
                "choices": [
                    {
                        "finish_reason": "stop",
                        "message": {
                            "content": '{"vote":"demonstrated","confidence":1,"rationale":"supported","evidence_ids":["E1"]}'
                        },
                    }
                ],
            },
        ]
        spec = run_eval.model_spec_from_string("openrouter://example/model")
        item = {"id": "tool-item", "record_dir": "/record"}

        with mock.patch.object(run_eval, "openrouter_request", side_effect=responses) as request, mock.patch.object(
            run_eval, "execute_tool", return_value={"evidence": [{"id": "E1"}]}
        ):
            raw, metadata, trace = run_eval.call_openrouter_tools(spec, item, "question", 30)

        self.assertIn('"vote":"demonstrated"', raw)
        self.assertEqual(metadata["usage"]["prompt_tokens"], 25)
        self.assertEqual(metadata["usage"]["completion_tokens"], 5)
        self.assertEqual(metadata["usage"]["total_tokens"], 30)
        self.assertAlmostEqual(metadata["usage"]["cost"], 0.03)
        self.assertEqual(metadata["usage"]["prompt_tokens_details"]["cached_tokens"], 7)
        self.assertEqual(metadata["usage"]["is_byok"], False)
        self.assertAlmostEqual(metadata["cost"], 0.03)
        self.assertEqual(metadata["tool_call_count"], 1)
        self.assertEqual(len(trace), 1)
        for call in request.call_args_list:
            self.assertNotIn("response_format", call.args[0])

    def test_tool_round_sends_back_the_assistant_message_as_pi_does(self):
        first = tool_call_response({"prompt_tokens": 10, "completion_tokens": 2, "total_tokens": 12})
        message = first["choices"][0]["message"]
        message["refusal"] = None
        message["reasoning"] = "List the evidence first."
        message["tool_calls"][0]["function"]["arguments"] = " { } "
        final = {
            "id": "round-2",
            "model": "example/model",
            "usage": {},
            "choices": [{"finish_reason": "stop", "message": {"content": "{}"}}],
        }
        spec = run_eval.model_spec_from_string("openrouter://example/model")

        with mock.patch.object(run_eval, "openrouter_request", side_effect=[first, final]) as request, mock.patch.object(
            run_eval, "execute_tool", return_value={"evidence": [{"id": "E1"}]}
        ):
            run_eval.call_openrouter_tools(spec, {"id": "tool-item", "record_dir": "/record"}, "question", 30)

        sent = request.call_args_list[1].args[0]["messages"]
        self.assertEqual(
            sent[2],
            {
                "role": "assistant",
                "content": None,
                "tool_calls": [
                    {"id": "call-1", "type": "function", "function": {"name": "list_evidence", "arguments": "{}"}}
                ],
                "reasoning": "List the evidence first.",
            },
        )
        self.assertEqual(set(sent[3]), {"role", "tool_call_id", "content"})

    def test_each_tool_round_writes_a_log_line(self):
        responses = [
            tool_call_response({}),
            tool_call_response({}),
            {"id": "final", "model": "example/model", "usage": {}, "choices": [{"finish_reason": "stop", "message": {"content": "{}"}}]},
        ]
        spec = run_eval.model_spec_from_string("openrouter://example/model")

        with mock.patch.object(run_eval, "openrouter_request", side_effect=responses), mock.patch.object(
            run_eval, "execute_tool", return_value={"evidence": []}
        ), mock.patch("builtins.print") as printed:
            run_eval.call_openrouter_tools(spec, {"id": "tool-item", "record_dir": "/record"}, "question", 30)

        lines = [json.loads(call.args[0]) for call in printed.call_args_list]
        self.assertEqual(
            [(line["kind"], line["item_id"], line["round"]) for line in lines],
            [("tool_round", "tool-item", 1), ("tool_round", "tool-item", 2)],
        )
        self.assertTrue(all(call.kwargs.get("flush") for call in printed.call_args_list))

    def test_assistant_replay_prefers_reasoning_details_and_keeps_text(self):
        message = {
            "content": "Reading the record.",
            "reasoning": "plain reasoning",
            "reasoning_details": [{"type": "reasoning.encrypted", "data": "opaque"}],
            "refusal": None,
        }
        calls = [{"id": "call-2", "name": "read_evidence", "arguments": {"evidence_id": "E1"}}]

        replay = run_eval.assistant_replay(message, calls)

        self.assertEqual(replay["content"], "Reading the record.")
        self.assertEqual(replay["reasoning_details"], message["reasoning_details"])
        self.assertNotIn("reasoning", replay)
        self.assertNotIn("refusal", replay)
        self.assertEqual(replay["tool_calls"][0]["function"]["arguments"], '{"evidence_id": "E1"}')


class RequestParameterTests(unittest.TestCase):
    def test_requests_send_no_temperature_or_response_format(self):
        spec = run_eval.model_spec_from_string("openrouter://example/model")
        messages = [{"role": "user", "content": "question"}]
        ordinary = run_eval.batch_request_body(spec, {"messages": messages, "uses_tools": False})
        tool = run_eval.batch_request_body(spec, {"messages": messages, "uses_tools": True})
        response = {"id": "r", "model": "example/model", "usage": {}, "choices": [{"finish_reason": "stop", "message": {"content": "{}"}}]}
        with mock.patch.object(run_eval, "openrouter_request", return_value=response) as request:
            run_eval.call_openrouter(spec, "question", 30)
        direct = request.call_args.args[0]

        for payload in (ordinary, tool, direct):
            self.assertNotIn("response_format", payload)
            self.assertNotIn("temperature", payload)
            self.assertNotIn("top_p", payload)
            self.assertEqual(payload["max_tokens"], run_eval.MAX_OUTPUT_TOKENS)
        self.assertEqual(run_eval.MAX_OUTPUT_TOKENS, 16384)
        self.assertNotIn("tools", ordinary)
        self.assertEqual(tool["tool_choice"], "auto")

    def test_spec_request_values_are_sent(self):
        spec = run_eval.model_spec_from_object(
            {"openrouter_model_id": "example/model", "request": {"temperature": 0.2, "top_p": 0.9, "max_tokens": 2048}},
            "test",
        )

        payload = run_eval.openrouter_payload(spec, [])

        self.assertEqual(payload["temperature"], 0.2)
        self.assertEqual(payload["top_p"], 0.9)
        self.assertEqual(payload["max_tokens"], 2048)


class CompletionRetryTests(unittest.TestCase):
    def run_request(self, side_effect):
        with mock.patch.object(run_eval, "openrouter_json_request", side_effect=side_effect) as request, mock.patch.object(
            run_eval.time, "sleep"
        ) as sleep, mock.patch("builtins.print"):
            try:
                body = run_eval.openrouter_request({"model": "example/model"}, 90)
            except Exception as exc:
                body = exc
        return body, request.call_count, [call.args[0] for call in sleep.call_args_list]

    def test_transient_failures_use_council_retry_delays(self):
        success = (200, {"choices": [{"message": {"content": "{}"}}]})
        failures = [
            run_eval.OpenRouterHTTPError(408, "request timeout"),
            TimeoutError("timed out"),
            http.client.IncompleteRead(b"partial", 10),
        ]

        body, calls, sleeps = self.run_request([*failures, success])

        self.assertEqual(body, success[1])
        self.assertEqual(calls, 4)
        self.assertEqual(sleeps, [0, 5, 30])

    def test_http_5xx_is_not_retried(self):
        for status in (500, 502, 503, 504):
            with self.subTest(status=status):
                error, calls, sleeps = self.run_request(run_eval.OpenRouterHTTPError(status, "unavailable"))

                self.assertIsInstance(error, run_eval.OpenRouterHTTPError)
                self.assertEqual(calls, 1)
                self.assertEqual(sleeps, [])

    def test_rate_limit_and_in_flight_budget_wait_for_retry_after_or_back_off(self):
        in_flight = {"error": {"code": 402, "metadata": {"reason": "in_flight_budget_exhausted"}}}
        success = (200, {"choices": [{"message": {"content": "{}"}}]})
        failures = [
            run_eval.OpenRouterHTTPError(429, "limited", None, 7.0),
            run_eval.OpenRouterHTTPError(429, "limited"),
            run_eval.OpenRouterBudgetError(402, "in flight", in_flight),
        ]

        body, calls, sleeps = self.run_request([*failures, success])

        self.assertEqual(body, success[1])
        self.assertEqual(calls, 4)
        self.assertEqual(sleeps, [7.0, 10.0, 20.0])

    def test_rate_limit_stops_after_six_attempts(self):
        error, calls, sleeps = self.run_request([run_eval.OpenRouterHTTPError(429, "limited")] * 6)

        self.assertIsInstance(error, run_eval.OpenRouterHTTPError)
        self.assertEqual(calls, 6)
        self.assertEqual(sleeps, [5.0, 10.0, 20.0, 40.0, 80.0])

    def test_payment_required_is_a_budget_error_without_retry(self):
        body = {"error": {"code": 402, "message": "Insufficient credits", "metadata": {"reason": "weight_exceeds_budget"}}}
        http_error = urllib.error.HTTPError(
            "https://openrouter.ai/api/v1/chat/completions",
            402,
            "Payment Required",
            email.message.Message(),
            io.BytesIO(json.dumps(body).encode()),
        )

        with mock.patch.object(run_eval, "load_openrouter_key", return_value="key"), mock.patch.object(
            run_eval.urllib.request, "urlopen", side_effect=http_error
        ) as urlopen, mock.patch.object(run_eval.time, "sleep") as sleep:
            with self.assertRaises(run_eval.OpenRouterBudgetError):
                run_eval.openrouter_request({"model": "example/model"}, 90)

        self.assertEqual(urlopen.call_count, 1)
        sleep.assert_not_called()

    def test_retry_after_reads_seconds_date_or_error_metadata(self):
        later = email.utils.format_datetime(dt.datetime.now(dt.timezone.utc) + dt.timedelta(seconds=60), usegmt=True)

        self.assertEqual(run_eval.parse_retry_after("12", None), 12.0)
        self.assertTrue(50 <= run_eval.parse_retry_after(later, None) <= 60)
        self.assertEqual(run_eval.parse_retry_after(None, {"error": {"metadata": {"retry_after_seconds": 3}}}), 3.0)
        self.assertIsNone(run_eval.parse_retry_after(None, {"error": {}}))

    def test_completion_request_does_not_retry_http_400(self):
        failure = run_eval.OpenRouterHTTPError(400, "bad request")

        with mock.patch.object(run_eval, "openrouter_json_request", side_effect=failure) as request, mock.patch.object(
            run_eval.time, "sleep"
        ) as sleep:
            with self.assertRaises(run_eval.OpenRouterHTTPError):
                run_eval.openrouter_request({"model": "example/model"}, 90)

        self.assertEqual(request.call_count, 1)
        sleep.assert_not_called()

    def test_incomplete_read_is_retryable(self):
        self.assertTrue(run_eval.retryable_completion_error(http.client.IncompleteRead(b"partial", 10)))

    def test_later_failure_preserves_completed_round_metadata_and_trace(self):
        first_response = tool_call_response(
            {"prompt_tokens": 10, "completion_tokens": 2, "total_tokens": 12, "cost": 0.01}
        )
        spec = run_eval.model_spec_from_string("openrouter://example/model")

        with mock.patch.object(run_eval, "openrouter_request", side_effect=[first_response, TimeoutError("timed out")]), mock.patch.object(
            run_eval, "execute_tool", return_value={"evidence": [{"id": "E1"}]}
        ):
            with self.assertRaises(run_eval.ToolRoundError) as raised:
                run_eval.call_openrouter_tools(spec, {"id": "tool-item", "record_dir": "/record"}, "question", 30)

        failure = raised.exception
        self.assertIsInstance(failure.cause, TimeoutError)
        self.assertEqual(failure.metadata["usage"]["total_tokens"], 12)
        self.assertAlmostEqual(failure.metadata["cost"], 0.01)
        self.assertEqual(failure.metadata["tool_rounds"], 1)
        self.assertEqual(failure.metadata["tool_call_count"], 1)
        self.assertEqual(failure.trace, [{"tool": "list_evidence", "args": {}, "result": {"evidence": [{"id": "E1"}]}}])

    def test_run_row_preserves_completed_round_metadata_and_trace(self):
        first_response = tool_call_response(
            {"prompt_tokens": 10, "completion_tokens": 2, "total_tokens": 12, "cost": 0.01}
        )
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            questions = tmp_path / "questions.jsonl"
            prompt = tmp_path / "prompt.md"
            out = tmp_path / "out"
            item = {"id": "tool-item", "prompt": "Assess the record.", "mode": "tool_record", "record_dir": "/record"}
            questions.write_text(json.dumps(item) + "\n")
            prompt.write_text("Evaluate the question.")
            argv = [
                "run_eval.py",
                "--questions", str(questions),
                "--prompt", str(prompt),
                "--models", "openrouter://example/model",
                "--out", str(out),
                "--trials", "1",
                "--tool-mode", "function",
            ]
            with mock.patch.object(sys, "argv", argv), mock.patch.object(
                run_eval, "openrouter_request", side_effect=[first_response, TimeoutError("timed out")]
            ), mock.patch.object(run_eval, "execute_tool", return_value={"evidence": [{"id": "E1"}]}), mock.patch(
                "builtins.print"
            ):
                self.assertEqual(run_eval.main(), 0)

            row = json.loads((out / "raw_results.jsonl").read_text())

        self.assertEqual(row["metadata"]["error_type"], "timeout")
        self.assertEqual(row["metadata"]["usage"]["total_tokens"], 12)
        self.assertAlmostEqual(row["metadata"]["cost"], 0.01)
        self.assertEqual(row["metadata"]["tool_call_count"], 1)
        self.assertEqual(row["tool_trace"], [{"tool": "list_evidence", "args": {}, "result": {"evidence": [{"id": "E1"}]}}])


def ordinary_item(item_id: str) -> dict:
    return {"id": item_id, "prompt": "Answer.", "mode": "single_turn", "answer_type": "short_answer"}


class EvalRunStopTests(unittest.TestCase):
    def run_main(self, items, call_openrouter, *options):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        root = Path(temporary.name)
        questions = root / "questions.jsonl"
        prompt = root / "prompt.md"
        out = root / "out"
        questions.write_text("".join(json.dumps(item) + "\n" for item in items))
        prompt.write_text("Evaluate the question.")
        argv = [
            "run_eval.py",
            "--questions", str(questions),
            "--prompt", str(prompt),
            "--models", "openrouter://example/model",
            "--out", str(out),
            "--trials", "1",
            *options,
        ]
        with mock.patch.object(sys, "argv", argv), mock.patch.object(
            run_eval, "call_openrouter", side_effect=call_openrouter
        ) as call, mock.patch("builtins.print") as printed:
            status = run_eval.main()
        rows = [json.loads(line) for line in (out / "raw_results.jsonl").read_text().splitlines()]
        events = [json.loads(c.args[0]).get("kind") for c in printed.call_args_list if c.args and c.args[0].startswith("{")]
        return status, rows, call.call_count, events

    def test_model_stops_at_the_deciding_provider_error(self):
        items = [ordinary_item(f"item-{index}") for index in range(1, 5)]
        failures = [
            TimeoutError("timed out"),
            run_eval.OpenRouterHTTPError(400, "bad request"),
            run_eval.OpenRouterHTTPError(404, "no endpoints"),
            run_eval.OpenRouterHTTPError(400, "bad request"),
        ]

        status, rows, calls, events = self.run_main(items, failures, "--stop-after-provider-errors", "2")

        self.assertEqual(status, 0)
        self.assertEqual(calls, 3)
        self.assertEqual([row["metadata"]["error_type"] for row in rows], ["timeout", "provider_error", "provider_error"])
        self.assertIn("provider_error_stop", events)

    def test_without_the_option_every_item_runs(self):
        items = [ordinary_item(f"item-{index}") for index in range(1, 4)]

        status, rows, calls, _ = self.run_main(items, [run_eval.OpenRouterHTTPError(400, "bad request")] * 3)

        self.assertEqual(status, 0)
        self.assertEqual(calls, 3)
        self.assertEqual(len(rows), 3)

    def test_budget_error_stops_the_run_with_its_exit_status(self):
        items = [ordinary_item(f"item-{index}") for index in range(1, 4)]
        answer = ('{"answer":"A","confidence":1,"rationale":"r","evidence_ids":[]}', {}, [])
        budget = run_eval.OpenRouterBudgetError(402, "insufficient credits")

        status, rows, calls, events = self.run_main(items, [answer, budget])

        self.assertEqual(status, run_eval.BUDGET_EXIT_CODE)
        self.assertEqual(calls, 2)
        self.assertEqual([row["item_id"] for row in rows], ["item-1"])
        self.assertIn("budget_stop", events)

    def test_budget_error_inside_a_tool_round_stops_the_run(self):
        spec = run_eval.model_spec_from_string("openrouter://example/model")
        budget = run_eval.OpenRouterBudgetError(402, "insufficient credits")
        with mock.patch.object(run_eval, "openrouter_request", side_effect=budget):
            with self.assertRaises(run_eval.ToolRoundError) as raised:
                run_eval.call_openrouter_tools(spec, {"id": "tool-item", "record_dir": "/record"}, "question", 30)
        self.assertIs(raised.exception.cause, budget)

    def test_scorer_counts_the_evaluator_provider_error_types(self):
        self.assertIs(score_eval.PROVIDER_ERROR_TYPES, run_eval.PROVIDER_ERROR_TYPES)
        item = {"id": "item", "category": "basic_reasoning", "mode": "single_turn", "answer_type": "multiple_choice", "gold": "A", "rubric": {}}
        scores = [
            score_eval.score_one(
                item,
                {
                    "item_id": "item",
                    "model": "example/model",
                    "trial_index": 1,
                    "raw_response": "",
                    "parsed_response": None,
                    "tool_trace": [],
                    "metadata": {"error": "failed", "error_type": error_type},
                },
            )
            for error_type in sorted(run_eval.PROVIDER_ERROR_TYPES | {"timeout", "context_limit"})
        ]

        summary = score_eval.summarize_model(scores)

        self.assertEqual(summary["operational_metrics"]["provider_error_count"], len(run_eval.PROVIDER_ERROR_TYPES))


class BatchApiTests(unittest.TestCase):
    def test_batch_tool_round_sends_back_the_rebuilt_assistant_message(self):
        spec = run_eval.model_spec_from_string("openrouter://example/model:batch")
        item = {"id": "tool-item", "prompt": "Assess.", "mode": "tool_record", "record_dir": "/record"}
        tool_body = tool_call_response({})
        tool_body["choices"][0]["message"]["refusal"] = None
        final_body = {"id": "final", "model": "example/model", "usage": {}, "choices": [{"finish_reason": "stop", "message": {"content": "{}"}}]}
        submitted = []

        def batch(_spec, requests, _timeout, round_index):
            submitted.append(requests)
            body = tool_body if round_index == 1 else final_body
            return {
                "id": f"batch-{round_index}",
                "status": "completed",
                "results": [
                    {"custom_id": request["custom_id"], "response": {"status_code": 200, "body": body}}
                    for request in requests
                ],
            }

        with mock.patch.object(run_eval, "openrouter_batch", side_effect=batch), mock.patch.object(
            run_eval, "execute_tool", return_value={"evidence": []}
        ):
            rows = run_eval.run_openrouter_batch_spec(spec, [item], "Prompt.", "function", 1, 30)

        replayed = submitted[1][0]["body"]["messages"][2]
        self.assertEqual(rows[0]["raw_response"], "{}")
        self.assertNotIn("refusal", replayed)
        self.assertIsNone(replayed["content"])
        self.assertNotIn("response_format", submitted[0][0]["body"])

    def test_batch_budget_error_is_raised(self):
        spec = run_eval.model_spec_from_string("openrouter://example/model:batch")
        budget = run_eval.OpenRouterBudgetError(402, "insufficient credits")

        with mock.patch.object(run_eval, "openrouter_batch", side_effect=budget):
            with self.assertRaises(run_eval.OpenRouterBudgetError):
                run_eval.run_openrouter_batch_spec(spec, [ordinary_item("one")], "Prompt.", "function", 1, 30)


class ToolFailureScoringTests(unittest.TestCase):
    def test_boolean_confidence_fails_schema(self):
        item = {"mode": "single_turn"}
        response = {
            "answer": "A",
            "confidence": True,
            "rationale": "Supported.",
            "evidence_ids": [],
        }

        valid, error = score_eval.schema_valid(item, response)

        self.assertFalse(valid)
        self.assertEqual(error, "invalid confidence")

    def test_surrounding_text_fails_strict_json_scoring(self):
        raw = 'Answer: {"answer":"A","confidence":1,"rationale":"Supported.","evidence_ids":[]}'
        item = {
            "id": "item",
            "category": "basic_reasoning",
            "mode": "single_turn",
            "answer_type": "multiple_choice",
            "gold": "A",
            "rubric": {},
        }
        row = {
            "item_id": "item",
            "model": "example/model",
            "trial_index": 1,
            "raw_response": raw,
            "parsed_response": run_eval.parse_maybe_json(raw),
            "tool_trace": [],
            "metadata": {"error": "", "error_type": ""},
        }

        score = score_eval.score_one(item, row)
        summary = score_eval.summarize_model([score])

        self.assertIsNone(row["parsed_response"])
        self.assertFalse(score["schema_valid"])
        self.assertTrue(score["malformed_json"])
        self.assertEqual(summary["operational_metrics"]["malformed_json_count"], 1)

    def test_reply_that_is_one_fenced_block_parses(self):
        answer = {"answer": "A", "confidence": 1, "rationale": "Supported.", "evidence_ids": []}
        body = json.dumps(answer)

        for raw in (f"```json\n{body}\n```", f"\n```\n{body}\n```\n", f"```JSON\n{body}\n```"):
            with self.subTest(raw=raw):
                self.assertEqual(run_eval.parse_maybe_json(raw), answer)

    def test_fence_with_surrounding_text_fails_strict_json_scoring(self):
        body = '{"answer":"A","confidence":1,"rationale":"Supported.","evidence_ids":[]}'

        for raw in (
            f"Answer:\n```json\n{body}\n```",
            f"```json\n{body}\n```\nThat is my answer.",
            f"```json\n{body}\n```\n```json\n{body}\n```",
            f"```json {body} ```",
        ):
            with self.subTest(raw=raw):
                self.assertIsNone(run_eval.parse_maybe_json(raw))

    def test_tool_execution_error_counts_as_tool_call_failure(self):
        item = {
            "id": "tool-item",
            "category": "tool_evidence_use",
            "mode": "tool_record",
            "allowed_tools": ["list_evidence", "read_evidence"],
            "vote_options": ["demonstrated", "not_demonstrated", "indeterminate"],
            "gold": {"vote": "demonstrated"},
            "required_citations": ["E1"],
            "rubric": {},
        }
        row = {
            "item_id": "tool-item",
            "model": "example/model",
            "trial_index": 1,
            "raw_response": "present",
            "parsed_response": {
                "vote": "demonstrated",
                "confidence": 1,
                "rationale": "The evidence supports the vote.",
                "evidence_ids": ["E1"],
            },
            "tool_trace": [
                {"tool": "list_evidence", "args": {}, "result": {"evidence": [{"id": "E1"}]}},
                {"tool": "read_evidence", "args": {"evidence_id": "E1"}, "result": {"content": "record"}},
            ],
            "metadata": {"tool_error_count": 1, "error": "", "error_type": ""},
        }

        with mock.patch.object(score_eval, "evidence_ids", return_value={"E1"}):
            score = score_eval.score_one(item, row)
        summary = score_eval.summarize_model([score])

        self.assertFalse(score["tool_valid"])
        self.assertEqual(summary["operational_metrics"]["tool_call_failure_count"], 1)

    def test_tool_trace_error_is_detected_without_metadata_count(self):
        row = {
            "metadata": {"tool_error_count": 0},
            "tool_trace": [{"tool": "read_evidence", "result": {"error": "unknown evidence id"}}],
        }

        self.assertTrue(score_eval.tool_execution_failed(row))


if __name__ == "__main__":
    unittest.main()
