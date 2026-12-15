package runner

import (
	"os"
	"path/filepath"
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

func testLawyerView(phase string) map[string]any {
	return map[string]any{
		"ok": true,
		"view": map[string]any{
			"role": "plaintiff",
			"state": map[string]any{
				"case": map[string]any{
					"phase": phase,
					"docket": []any{
						map[string]any{"title": "Complaint filed", "description": "plaintiff: complaint"},
						map[string]any{"title": "Voir dire question proposed", "description": "plaintiff to J1: question"},
						map[string]any{"title": "Voir dire question allowed", "description": "judge allowed plaintiff question to J1: relevant"},
						map[string]any{"title": "Voir dire answer", "description": "J1 to plaintiff: answer"},
						map[string]any{"title": "Jury empaneled", "description": "selected jurors: J1"},
					},
				},
			},
		},
	}
}

func testViewDocketTitles(view map[string]any) []string {
	inner, _ := view["view"].(map[string]any)
	state, _ := inner["state"].(map[string]any)
	caseObj, _ := state["case"].(map[string]any)
	docket, _ := caseObj["docket"].([]any)
	titles := make([]string, 0, len(docket))
	for _, entry := range docket {
		fields, _ := entry.(map[string]any)
		title, _ := fields["title"].(string)
		titles = append(titles, title)
	}
	return titles
}

func TestLawyerPromptViewOmitsVoirDireEntriesAfterJurySelection(t *testing.T) {
	during := testLawyerView("voir_dire")
	if got := strings.Join(testViewDocketTitles(lawyerPromptView(during)), "|"); got != strings.Join(testViewDocketTitles(during), "|") {
		t.Fatalf("docket during voir dire = %q, want every entry", got)
	}
	after := testLawyerView("openings")
	got := strings.Join(testViewDocketTitles(lawyerPromptView(after)), "|")
	if got != "Complaint filed|Jury empaneled" {
		t.Fatalf("docket after jury selection = %q", got)
	}
	if len(testViewDocketTitles(after)) != 5 {
		t.Fatalf("lawyerPromptView changed its argument: %q", testViewDocketTitles(after))
	}
}

func TestBuildSystemPromptFiltersOnlyLawyerViews(t *testing.T) {
	r := &Runner{prompts: testPromptCatalog(t)}
	for _, test := range []struct {
		role string
		want bool
	}{
		{"plaintiff", false},
		{"defendant", false},
		{"judge", true},
	} {
		prompt, err := r.buildSystemPrompt(spec.RoleSpec{Name: test.role}, testLawyerView("openings"))
		if err != nil {
			t.Fatalf("buildSystemPrompt(%s): %v", test.role, err)
		}
		if strings.Contains(prompt, "Voir dire answer") != test.want {
			t.Fatalf("%s prompt contains voir dire answer = %t, want %t", test.role, !test.want, test.want)
		}
	}
}

// The prompt filter matches the engine's voir dire docket titles by prefix.
// This test fails if the engine renames one of them.
func TestEngineVoirDireDocketTitlesUseFilterPrefix(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "engine", "ADC", "Core.lean"))
	if err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Voir dire question proposed", "Voir dire question allowed", "Voir dire question disallowed", "Voir dire answer"} {
		if !strings.HasPrefix(title, voirDireDocketTitlePrefix) {
			t.Fatalf("title %q lacks prefix %q", title, voirDireDocketTitlePrefix)
		}
		if !strings.Contains(string(source), `"`+title+`"`) {
			t.Fatalf("engine source has no docket title %q", title)
		}
	}
}
