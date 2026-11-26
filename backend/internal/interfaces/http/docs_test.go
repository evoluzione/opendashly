package http

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"testing"

	"opendashly/backend/internal/interfaces/http/docs"
	handlers "opendashly/backend/internal/interfaces/http/handlers"

	"github.com/go-chi/chi/v5"
)

// TestOpenAPISpecMatchesRouter fails when a route is added or removed without
// updating docs/openapi.json (or the other way round).
func TestOpenAPISpecMatchesRouter(t *testing.T) {
	router := NewRouter(RouterConfig{
		AuthHandler:      &handlers.AuthHandler{},
		UsersHandler:     &handlers.UsersHandler{},
		ServicesHandler:  &handlers.ServicesHandler{},
		RetentionHandler: &handlers.RetentionHandler{},
	}).(chi.Routes)

	routed := map[string]bool{}
	err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if route != "/api/openapi.json" && route != "/docs" {
			routed[method+" "+route] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk routes: %v", err)
	}

	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(docs.SpecJSON, &spec); err != nil {
		t.Fatalf("parse openapi.json: %v", err)
	}
	documented := map[string]bool{}
	for path, ops := range spec.Paths {
		for method := range ops {
			if method != "parameters" {
				documented[strings.ToUpper(method)+" "+path] = true
			}
		}
	}

	if missing := diff(routed, documented); len(missing) > 0 {
		t.Errorf("routes missing from openapi.json: %v", missing)
	}
	if stale := diff(documented, routed); len(stale) > 0 {
		t.Errorf("openapi.json documents routes that do not exist: %v", stale)
	}
}

func diff(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
