package runner

import "strings"

func (r *Runner) legalToolSchemaLines(allowedTools []string) ([]string, error) {
	lines := make([]string, 0, len(allowedTools))
	seen := map[string]bool{}
	for _, toolName := range allowedTools {
		toolName = strings.TrimSpace(toolName)
		if toolName == "" || seen[toolName] {
			continue
		}
		seen[toolName] = true
		schema, err := r.toolSchema(toolName)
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
		lines = append(lines, "- "+toolName+": "+encoded)
	}
	return lines, nil
}

func issueText(issue correctionIssue) string {
	if strings.TrimSpace(issue.ActorMessage) != "" {
		return strings.TrimSpace(issue.ActorMessage)
	}
	if strings.TrimSpace(issue.Error) != "" {
		return strings.TrimSpace(issue.Error)
	}
	return "request failed"
}
