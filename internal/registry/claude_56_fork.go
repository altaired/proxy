package registry

import (
	"context"

	"github.com/MoeForge/moego/ojson"
	log "github.com/sirupsen/logrus"
)

func fetchGeneralCatalog(ctx context.Context, source string) ([]byte, string, error) {
	fetch := catalogFetcherWithSource(embeddedModelsJSON, modelsURLs, validateCatalogBytes)
	data, resolved, err := fetch(ctx, source)
	if err != nil || source != "" {
		return data, resolved, err
	}
	return withClaude56(data), resolved, nil
}

func withClaude56(data []byte) []byte {
	doc := ojson.NewDoc(data)
	for _, model := range []struct{ id, name string }{
		{"claude-opus-5-6", "Claude Opus 5.6"},
		{"claude-sonnet-5-6", "Claude Sonnet 5.6"},
	} {
		if doc.Get(`claude.#(id=="` + model.id + `")`).Exists() {
			continue
		}
		if err := doc.Set("claude.-1", map[string]any{
			"id":                        model.id,
			"display_name":              model.name,
			"created":                   1797811200,
			"object":                    "model",
			"owned_by":                  "anthropic",
			"type":                      "claude",
			"context_length":            1_000_000,
			"max_completion_tokens":     128_000,
			"supportedInputModalities":  []string{"text", "image"},
			"supportedOutputModalities": []string{"text"},
			"native_capabilities":       map[string]bool{"web_search": true},
			"thinking":                  ThinkingSupport{DynamicAllowed: true, Levels: []string{"low", "medium", "high", "xhigh", "max"}},
		}); err != nil {
			log.WithError(err).Warn("could not supplement Claude 5.6 catalog")
			return data
		}
	}
	return doc.Bytes()
}
