package http

import "strings"

// extractID extrai o ID da URL no formato /tasks/{id}
func extractID(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return ""
	}
	return parts[2]
}
