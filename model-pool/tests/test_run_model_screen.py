import importlib.util
import sys
import unittest
from pathlib import Path


TOOL_PATH = Path(__file__).resolve().parents[1] / "tools" / "run_model_screen.py"
SPEC = importlib.util.spec_from_file_location("run_model_screen", TOOL_PATH)
run_model_screen = importlib.util.module_from_spec(SPEC)
sys.modules[SPEC.name] = run_model_screen
SPEC.loader.exec_module(run_model_screen)


def variant(supported_parameters):
    return {
        "openrouter_model_id": "example/model",
        "endpoint_tag": "provider",
        "input_modalities": ["text"],
        "output_modalities": ["text"],
        "supported_parameters": supported_parameters,
    }


class MetadataPrecheckTests(unittest.TestCase):
    def test_requires_max_tokens_tools_and_tool_choice(self):
        self.assertEqual(run_model_screen.precheck_reasons(variant(["max_tokens", "tools", "tool_choice"])), [])
        self.assertEqual(
            run_model_screen.precheck_reasons(variant(["tools", "temperature", "response_format"])),
            ["max_tokens_unsupported", "tool_choice_unsupported"],
        )

    def test_missing_parameter_list_rejects_the_row(self):
        self.assertEqual(
            run_model_screen.precheck_reasons(variant(None)),
            ["max_tokens_unsupported", "tools_unsupported", "tool_choice_unsupported"],
        )


if __name__ == "__main__":
    unittest.main()
