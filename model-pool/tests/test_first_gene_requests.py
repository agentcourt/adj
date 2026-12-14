import importlib.util
import http.client
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock


TOOL_PATH = Path(__file__).resolve().parents[1] / "tools" / "run_first_gene_inference_embeddings.py"


def load_tool():
    name = "run_first_gene_inference_embeddings_requests_test"
    spec = importlib.util.spec_from_file_location(name, TOOL_PATH)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module


tool = load_tool()


class GeneRunTests(unittest.TestCase):
    def run_generator(self, completions, samples=2):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        root = Path(temporary.name)
        variants = root / "variants.jsonl"
        genes = root / "genes.json"
        persona = root / "persona.md"
        out = root / "out"
        variants.write_text(
            json.dumps(
                {
                    "combined_index": 1,
                    "endpoint_variant_id": "variant-1",
                    "openrouter_model_id": "example/model",
                    "endpoint_tag": "example-endpoint",
                    "quantization": "unknown",
                    "supported_parameters": ["max_tokens", "temperature", "top_p", "tools", "tool_choice"],
                }
            )
            + "\n"
        )
        genes.write_text(json.dumps(["Example gene"]) + "\n")
        persona.write_text("Persona.\n")
        argv = [
            "run_first_gene_inference_embeddings.py",
            "--out", str(out),
            "--variants", str(variants),
            "--genes", str(genes),
            "--persona", str(persona),
            "--samples", str(samples),
            "--completion-attempts", "1",
        ]
        with mock.patch.object(sys, "argv", argv), mock.patch.object(
            tool, "load_openrouter_key", return_value="key"
        ), mock.patch.object(tool, "load_openai_key", return_value="key"), mock.patch.object(
            tool, "spec_from_variant", return_value={}
        ), mock.patch.object(tool, "openrouter_completion", side_effect=completions) as completion, mock.patch.object(
            tool, "embedding_request", return_value=([0.25, 0.75], {})
        ) as embedding, mock.patch.object(tool, "hydrate_posthoc_generation_metadata"), mock.patch("builtins.print"):
            status = tool.main()
        records = [json.loads(line) for line in (out / "records.jsonl").read_text().splitlines()]
        summary = json.loads((out / "summary.json").read_text())
        return status, records, summary, completion, embedding

    def test_request_sends_only_the_output_limit(self):
        status, records, summary, completion, _ = self.run_generator([("reply", {}), ("reply", {})])

        self.assertEqual(status, 0)
        self.assertEqual(summary["requested_request_parameters"], {"max_tokens": 16384})
        self.assertEqual(completion.call_args.args[3], {"max_tokens": 16384})
        self.assertEqual(records[0]["request_parameters"], {"max_tokens": 16384})
        payload = tool.chat_payload({"openrouter_model_id": "example/model"}, "Persona.", "Gene", {"max_tokens": 16384, "temperature": 0.7})
        self.assertNotIn("temperature", payload)

    def test_empty_reply_is_a_completion_error_without_an_embedding(self):
        status, records, summary, _, embedding = self.run_generator(
            [("  \n", {"finish_reason": "length"}), ("reply", {})]
        )

        self.assertEqual(status, 1)
        self.assertEqual(records[0]["status"], "completion_error")
        self.assertEqual(records[0]["metadata"]["error_type"], "empty_response")
        self.assertIsNone(records[0]["embedding"])
        self.assertEqual(records[1]["status"], "ok")
        self.assertEqual(embedding.call_count, 1)
        self.assertEqual(summary["completion_error_count"], 1)

    def test_budget_error_writes_finished_records_and_stops(self):
        budget = tool.OpenRouterBudgetError(402, "insufficient credits")

        status, records, summary, completion, _ = self.run_generator([("reply", {}), budget], samples=3)

        self.assertEqual(status, tool.BUDGET_EXIT_CODE)
        self.assertEqual(completion.call_count, 2)
        self.assertEqual([record["sample_index"] for record in records], [1])
        self.assertTrue(summary["budget_stopped"])


class GeneRetryTests(unittest.TestCase):
    def test_retry_excludes_http_5xx_and_budget_errors(self):
        self.assertFalse(tool.retryable_completion_error(tool.OpenRouterHTTPError(502, "Bad Gateway")))
        self.assertFalse(tool.retryable_completion_error(tool.OpenRouterHTTPError(504, "Gateway Timeout")))
        self.assertFalse(tool.retryable_completion_error(tool.OpenRouterBudgetError(402, "insufficient credits")))
        self.assertFalse(tool.retryable_completion_error(RuntimeError("upstream said bad gateway")))
        self.assertTrue(tool.retryable_completion_error(tool.OpenRouterHTTPError(429, "rate limit")))
        self.assertTrue(tool.retryable_completion_error(http.client.IncompleteRead(b"partial", 10)))

    def test_retry_waits_for_the_parsed_retry_after(self):
        self.assertEqual(tool.retry_after_seconds(tool.OpenRouterHTTPError(429, "limited", None, 4.0)), 4.0)
        self.assertIsNone(tool.retry_after_seconds(RuntimeError("other")))


if __name__ == "__main__":
    unittest.main()
