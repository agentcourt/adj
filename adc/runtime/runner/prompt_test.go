package runner

import (
	"strings"
	"testing"

	adcprompts "github.com/agentcourt/adj/adc/runtime/prompts"
	"github.com/agentcourt/adj/adc/runtime/spec"
)

func testPromptCatalog(t *testing.T) *adcprompts.Catalog {
	t.Helper()
	catalog, err := adcprompts.Load(adcprompts.Options{})
	if err != nil {
		t.Fatalf("load prompt catalog: %v", err)
	}
	return catalog
}

func TestEffectiveRoleTemperatureUsesJurorOverrideOnlyForJurors(t *testing.T) {
	t.Parallel()

	general := 0.2
	juror := 0.8
	r := &Runner{
		cfg: Config{
			Temperature:      &general,
			JurorTemperature: &juror,
		},
	}

	gotJuror := r.effectiveRoleTemperature(spec.RoleSpec{Name: "juror"})
	if gotJuror == nil || *gotJuror != juror {
		t.Fatalf("juror temperature = %v, want %v", gotJuror, juror)
	}

	gotJudge := r.effectiveRoleTemperature(spec.RoleSpec{Name: "judge"})
	if gotJudge == nil || *gotJudge != general {
		t.Fatalf("judge temperature = %v, want %v", gotJudge, general)
	}
}

func TestEncodeJSONReturnsEncodingFailure(t *testing.T) {
	if _, err := encodeJSON(map[string]any{"unsupported": make(chan int)}); err == nil || !strings.Contains(err.Error(), "encode JSON") {
		t.Fatalf("encodeJSON error = %v", err)
	}
	if _, err := functionCallOutput("call-1", map[string]any{"unsupported": make(chan int)}); err == nil {
		t.Fatal("functionCallOutput accepted an unencodable result")
	}
}
