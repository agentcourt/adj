package modelrequest

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseModelRefRejectsQueryWithoutEchoingIt(t *testing.T) {
	t.Parallel()

	secret := "secret-value"
	_, err := ParseModelRef("openrouter://model?token=" + secret)
	if err == nil || !strings.Contains(err.Error(), "must not include a query") {
		t.Fatalf("error = %v", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error contains model query: %v", err)
	}
}

func TestParseJSONDerivesOpenRouterProviderFromInventoryRow(t *testing.T) {
	t.Parallel()

	raw := []byte(`{
		"catalog_snapshot_id":"snapshot-1",
		"openrouter_model_id":"deepseek/deepseek-v4-flash",
		"endpoint_tag":"deepinfra/fp4",
		"provider_name":"DeepInfra",
		"quantization":"fp4",
		"equivalence_key":{"openrouter_model_id":"deepseek/deepseek-v4-flash","quantization":"fp4"},
		"equivalence_class_size":2,
		"representative_endpoint_variant_id":"variant-1",
		"equivalent_endpoints":[{"provider_name":"DeepInfra"},{"provider_name":"Novita"}],
		"request":{"temperature":0,"top_p":1,"max_tokens":1024},
		"persona":{"id":"d715074-5","path":"personas/persons/d715074-5.txt"}
	}`)
	spec, err := ParseJSON(raw)
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	if spec.RuntimeModel() != "openrouter://deepseek/deepseek-v4-flash" {
		t.Fatalf("RuntimeModel = %q", spec.RuntimeModel())
	}
	if spec.Persona != "personas/persons/d715074-5.txt" {
		t.Fatalf("Persona = %q", spec.Persona)
	}
	provider := spec.ProviderBody()
	if got := provider["only"].([]string)[0]; got != "deepinfra/fp4" {
		t.Fatalf("provider.only[0] = %q", got)
	}
	if got := provider["allow_fallbacks"]; got != false {
		t.Fatalf("allow_fallbacks = %#v, want false", got)
	}
	if got := provider["require_parameters"]; got != true {
		t.Fatalf("require_parameters = %#v, want true", got)
	}
	if got := provider["quantizations"].([]string)[0]; got != "fp4" {
		t.Fatalf("provider.quantizations[0] = %q", got)
	}
	if spec.Request.Temperature == nil || *spec.Request.Temperature != 0 {
		t.Fatalf("temperature = %v, want 0", spec.Request.Temperature)
	}
	if spec.Request.TopP == nil || *spec.Request.TopP != 1 {
		t.Fatalf("top_p = %v, want 1", spec.Request.TopP)
	}
	if spec.MaxOutputTokens() == nil || *spec.MaxOutputTokens() != 1024 {
		t.Fatalf("MaxOutputTokens = %v, want 1024", spec.MaxOutputTokens())
	}
	if spec.Headers[openRouterMetadataHeader] != "enabled" {
		t.Fatalf("metadata header = %q", spec.Headers[openRouterMetadataHeader])
	}
	equivalenceClassSize, ok := spec.VariantMetadata["equivalence_class_size"].(json.Number)
	if !ok || equivalenceClassSize.String() != "2" {
		t.Fatalf("variant metadata did not preserve equivalence_class_size: %#v", spec.VariantMetadata)
	}
	if spec.VariantMetadata["representative_endpoint_variant_id"] != "variant-1" {
		t.Fatalf("variant metadata did not preserve representative_endpoint_variant_id: %#v", spec.VariantMetadata)
	}
}

func TestParseJSONOmitsUnknownQuantizationConstraint(t *testing.T) {
	t.Parallel()

	spec, err := ParseJSON([]byte(`{
		"openrouter_model_id":"deepseek/deepseek-v4-flash",
		"endpoint_tag":"alibaba",
		"quantization":"unknown",
		"persona":"p.txt"
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	provider := spec.ProviderBody()
	if provider == nil {
		t.Fatalf("ProviderBody = nil")
	}
	if _, ok := provider["quantizations"]; ok {
		raw, _ := json.Marshal(provider)
		t.Fatalf("ProviderBody includes unknown quantization: %s", raw)
	}
}

func TestParseJSONAcceptsExplicitProvider(t *testing.T) {
	t.Parallel()

	spec, err := ParseJSON([]byte(`{
		"endpoint":"openrouter",
		"model":"meta-llama/llama-3.3-70b-instruct",
		"provider":{"only":["deepinfra/turbo"],"allow_fallbacks":false,"require_parameters":true,"quantizations":["bf16","unknown"]},
		"headers":{"X-Test":"ok"},
		"persona":"p.txt"
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	provider := spec.ProviderBody()
	quantizations := provider["quantizations"].([]string)
	if len(quantizations) != 1 || quantizations[0] != "bf16" {
		t.Fatalf("quantizations = %#v, want [bf16]", quantizations)
	}
	if spec.Headers["X-Test"] != "ok" || spec.Headers[openRouterMetadataHeader] != "enabled" {
		t.Fatalf("headers = %#v", spec.Headers)
	}
}

func TestParseJSONEmptyProviderDisablesOpenRouterDerivation(t *testing.T) {
	t.Parallel()

	spec, err := ParseJSON([]byte(`{
		"openrouter_model_id":"deepseek/deepseek-r1",
		"endpoint_tag":"novita/fp8",
		"provider_name":"Novita",
		"quantization":"fp8",
		"provider":{}
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	if provider := spec.ProviderBody(); provider != nil {
		raw, _ := json.Marshal(provider)
		t.Fatalf("ProviderBody = %s, want nil", raw)
	}
	if spec.RuntimeModel() != "openrouter://deepseek/deepseek-r1" {
		t.Fatalf("RuntimeModel = %q", spec.RuntimeModel())
	}
}

func TestParseJSONRejectsEndpointModelString(t *testing.T) {
	t.Parallel()

	_, err := ParseJSON([]byte(`{"endpoint":"openrouter","model":"openrouter://openai/gpt-5","persona":"p.txt"}`))
	if err == nil {
		t.Fatalf("ParseJSON accepted endpoint-prefixed model")
	}
	if err.Error() != "request spec model must not include endpoint:// prefix" {
		t.Fatalf("error = %v", err)
	}
}

func TestParseJSONReadsNestedVariantParameterSupport(t *testing.T) {
	t.Parallel()

	spec, err := ParseJSON([]byte(`{
		"openrouter_model_id":"x-ai/grok-4.20-multi-agent",
		"endpoint_tag":"xai",
		"persona":"p.txt",
		"variant":{"supported_parameters":["max_tokens","response_format"]}
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	if supported, known := spec.SupportsParameter("tools"); supported || !known {
		t.Fatalf("SupportsParameter(tools) = %t, %t, want false, true", supported, known)
	}
	if supported, known := spec.SupportsParameter("response_format"); !supported || !known {
		t.Fatalf("SupportsParameter(response_format) = %t, %t, want true, true", supported, known)
	}
}

func TestParseJSONReadsEncodedSpecVariantMetadata(t *testing.T) {
	t.Parallel()

	spec, err := ParseJSON([]byte(`{
		"openrouter_model_id":"bytedance-seed/seed-2-1-turbo",
		"endpoint_tag":"seed/fp8",
		"persona":"p.txt",
		"variant":{"input_modalities":["text","image"],"pricing_prompt":"0.0000001"}
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	encoded, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal spec: %v", err)
	}
	decoded, err := ParseJSON(encoded)
	if err != nil {
		t.Fatalf("ParseJSON(encoded spec) error = %v", err)
	}
	for _, key := range []string{"input_modalities", "pricing_prompt"} {
		if _, ok := decoded.VariantMetadata[key]; !ok {
			t.Fatalf("decoded spec variant metadata missing %s: %#v", key, decoded.VariantMetadata)
		}
	}
}

func TestSupportsParameterReportsMissingOrMalformedMetadataUnknown(t *testing.T) {
	t.Parallel()

	for name, metadata := range map[string]map[string]any{
		"missing":   nil,
		"malformed": {"supported_parameters": "tools"},
	} {
		t.Run(name, func(t *testing.T) {
			spec := Spec{VariantMetadata: metadata}
			if supported, known := spec.SupportsParameter("tools"); supported || known {
				t.Fatalf("SupportsParameter(tools) = %t, %t, want false, false", supported, known)
			}
		})
	}
}

func TestReasoningEffortValidationAndRequestParsing(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"} {
		effort, err := ParseReasoningEffort(value)
		if err != nil {
			t.Fatalf("ParseReasoningEffort(%q): %v", value, err)
		}
		if string(effort) != value {
			t.Fatalf("ParseReasoningEffort(%q) = %q", value, effort)
		}
	}
	for _, value := range []string{"", "HIGH", "extreme"} {
		if _, err := ParseReasoningEffort(value); err == nil {
			t.Fatalf("ParseReasoningEffort(%q) accepted invalid value", value)
		}
	}

	spec, err := ParseJSON([]byte(`{
		"endpoint":"openai",
		"model":"gpt-5.4-mini",
		"request":{"reasoning_effort":"low"},
		"reasoning_effort":"xhigh"
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	if spec.ReasoningEffort() != "xhigh" {
		t.Fatalf("ReasoningEffort = %q, want xhigh", spec.ReasoningEffort())
	}
	if _, err := ParseJSON([]byte(`{"endpoint":"openai","model":"gpt-5","reasoning_effort":"extreme"}`)); err == nil {
		t.Fatal("ParseJSON accepted invalid reasoning_effort")
	}
	if _, err := ParseJSON([]byte(`{"endpoint":"openai","model":"gpt-5","reasoning_effort":1}`)); err == nil {
		t.Fatal("ParseJSON accepted non-string reasoning_effort")
	}
}

func TestMaxToolCallsRequestParsing(t *testing.T) {
	t.Parallel()

	spec, err := ParseJSON([]byte(`{
		"endpoint":"openai",
		"model":"gpt-5.4-mini",
		"request":{"max_tool_calls":6},
		"max_tool_calls":8
	}`))
	if err != nil {
		t.Fatalf("ParseJSON error = %v", err)
	}
	if spec.MaxToolCalls() == nil || *spec.MaxToolCalls() != 8 {
		t.Fatalf("MaxToolCalls = %v, want 8", spec.MaxToolCalls())
	}
	withOverride := spec.WithMaxToolCalls(10)
	if withOverride.MaxToolCalls() == nil || *withOverride.MaxToolCalls() != 10 {
		t.Fatalf("overridden MaxToolCalls = %v, want 10", withOverride.MaxToolCalls())
	}
	if unchanged := spec.WithMaxToolCalls(0); unchanged.MaxToolCalls() == nil || *unchanged.MaxToolCalls() != 8 {
		t.Fatalf("zero override changed MaxToolCalls to %v", unchanged.MaxToolCalls())
	}
}

func TestMaxToolCallsRejectsInvalidConfiguredValues(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"0", "-1", "1.5", `"8"`, "null"} {
		_, err := ParseJSON([]byte(`{"endpoint":"openai","model":"gpt-5.4-mini","request":{"max_tool_calls":` + value + `}}`))
		if err == nil || !strings.Contains(err.Error(), "max_tool_calls") {
			t.Fatalf("max_tool_calls %s error = %v", value, err)
		}
	}
}
