package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func decodeBody(r *http.Request, dst any) error {
	if r.Body == nil {
		return fmt.Errorf("request body is required")
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	return nil
}
func requireMethod(r *http.Request, want string) error {
	if r.Method != want {
		return fmt.Errorf("method %s is not allowed", r.Method)
	}
	return nil
}
func pathParts(path string) []string {
	out := make([]string, 0)
	for _, part := range splitPath(path) {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
func splitPath(path string) []string {
	var out []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			out = append(out, path[start:i])
			start = i + 1
		}
	}
	out = append(out, path[start:])
	return out
}

func CheckMethod(r *http.Request, want string) error { return requireMethod(r, want) }
