package runner

import (
	"maps"
	"strings"

	adcprompts "github.com/agentcourt/adj/adc/runtime/prompts"
	"github.com/agentcourt/adj/adc/runtime/spec"
)

func (r *Runner) roleSpec(roleName string) spec.RoleSpec {
	if role, ok := r.roles[roleName]; ok {
		return role
	}
	return spec.RoleSpec{Name: roleName}
}

func (r *Runner) effectiveRoleModel(role spec.RoleSpec) string {
	if strings.TrimSpace(role.Model) != "" {
		return strings.TrimSpace(role.Model)
	}
	if strings.TrimSpace(r.cfg.Model) != "" {
		return strings.TrimSpace(r.cfg.Model)
	}
	return strings.TrimSpace(r.scenario.Model)
}

func (r *Runner) effectiveRoleModelByName(roleName string) string {
	return r.effectiveRoleModel(r.roleSpec(roleName))
}

func (r *Runner) effectiveRoleTemperature(role spec.RoleSpec) *float64 {
	if role.Name == "juror" && r.cfg.JurorTemperature != nil {
		return r.cfg.JurorTemperature
	}
	if role.Temperature != nil {
		return role.Temperature
	}
	if r.cfg.Temperature != nil {
		return r.cfg.Temperature
	}
	return r.scenario.Temperature
}

func (r *Runner) effectiveRoleTemperatureByName(roleName string) *float64 {
	return r.effectiveRoleTemperature(r.roleSpec(roleName))
}

func (r *Runner) buildSystemPrompt(role spec.RoleSpec, view map[string]any) (string, error) {
	renderer, err := r.runtimePromptRenderer()
	if err != nil {
		return "", err
	}
	if role.Name == "plaintiff" || role.Name == "defendant" {
		view = lawyerPromptView(view)
	}
	return renderer.RenderSystemPrompt(role, view)
}

// voirDireDocketTitlePrefix begins the titles of the engine's voir dire
// question, ruling, and answer docket entries.
const voirDireDocketTitlePrefix = "Voir dire "

// lawyerPromptView returns the role view for a lawyer's prompt.  Outside jury
// selection it omits the voir dire docket entries, because get_juror_context
// returns each juror's questionnaire and voir dire answers.  The case state
// and the view are unchanged.
func lawyerPromptView(view map[string]any) map[string]any {
	inner, _ := view["view"].(map[string]any)
	state, _ := inner["state"].(map[string]any)
	caseObj, _ := state["case"].(map[string]any)
	docket, _ := caseObj["docket"].([]any)
	if len(docket) == 0 || caseObj["phase"] == "voir_dire" {
		return view
	}
	kept := make([]any, 0, len(docket))
	for _, entry := range docket {
		fields, _ := entry.(map[string]any)
		if title, _ := fields["title"].(string); strings.HasPrefix(title, voirDireDocketTitlePrefix) {
			continue
		}
		kept = append(kept, entry)
	}
	if len(kept) == len(docket) {
		return view
	}
	caseOut := maps.Clone(caseObj)
	caseOut["docket"] = kept
	stateOut := maps.Clone(state)
	stateOut["case"] = caseOut
	innerOut := maps.Clone(inner)
	innerOut["state"] = stateOut
	out := maps.Clone(view)
	out["view"] = innerOut
	return out
}

func (r *Runner) buildOpportunityPrompt(role spec.RoleSpec, opportunity leanOpportunity) (string, error) {
	renderer, err := r.runtimePromptRenderer()
	if err != nil {
		return "", err
	}
	return renderer.RenderOpportunityPrompt(role, promptOpportunityFromLean(opportunity))
}

func (r *Runner) runtimePromptRenderer() (*PromptRenderer, error) {
	if r.promptRenderer != nil {
		return r.promptRenderer, nil
	}
	if r.prompts == nil {
		promptCatalog, err := adcprompts.Load(adcprompts.Options{})
		if err != nil {
			return nil, err
		}
		r.prompts = promptCatalog
	}
	if r.schemaDescriptions == nil {
		descriptions, err := loadSchemaPropertyDescriptions(r.prompts)
		if err != nil {
			return nil, err
		}
		r.schemaDescriptions = descriptions
	}
	r.promptRenderer = newPromptRenderer(r.prompts, r.schemaDescriptions, r.courtProfile)
	return r.promptRenderer, nil
}

func promptValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "(none)"
	}
	return value
}

func promptList(values []string) string {
	if len(values) == 0 {
		return "(none)"
	}
	return strings.Join(values, ", ")
}

func promptSections(values []string) string {
	if len(values) == 0 {
		return "(none)"
	}
	return strings.Join(values, "\n\n")
}

func promptJSON(value map[string]any) (string, error) {
	if len(value) == 0 {
		return "{}", nil
	}
	return encodeJSON(value)
}

func passAction(mayPass bool) string {
	if mayPass {
		return "pass_turn"
	}
	return "(unavailable)"
}
