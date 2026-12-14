package runner

import (
	"fmt"
	"strings"
)

func (r *Runner) buildTurnPrompt(roleName string, basePrompt string, allowedTools []string) (string, error) {
	renderer, err := r.runtimePromptRenderer()
	if err != nil {
		return "", err
	}
	return renderer.RenderTurnPrompt(roleName, basePrompt, allowedTools)
}

func toolSchemaPromptLinesWithErrorResolver(allowedTools []string, resolveSchema func(string) (map[string]any, error)) ([]string, error) {
	seen := map[string]bool{}
	lines := make([]string, 0, len(allowedTools))
	for _, toolName := range allowedTools {
		toolName = strings.TrimSpace(toolName)
		if toolName == "" || seen[toolName] {
			continue
		}
		seen[toolName] = true
		schema, err := resolveSchema(toolName)
		if err != nil {
			return nil, err
		}
		if schema == nil {
			continue
		}
		encoded, err := encodeJSON(schema)
		if err != nil {
			return nil, err
		}
		lines = append(lines, fmt.Sprintf("Tool `%s` payload: %s", toolName, encoded))
	}
	return lines, nil
}

func (r *Runner) collectToolCards(roleName string, allowedTools []string) ([]string, error) {
	renderer, err := r.runtimePromptRenderer()
	if err != nil {
		return nil, err
	}
	return renderer.collectToolCards(roleName, allowedTools)
}
