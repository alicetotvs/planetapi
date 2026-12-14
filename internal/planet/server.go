//go:generate go run github.com/cloud104/oapi-codegen/cmd/oapi-codegen@latest --config=../../docs/server.cfg.yaml ../../docs/openapi.yaml
package planet

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewServer() (*http.Server, error) {
	r := chi.NewRouter()
	r.Use(requestLogger)
	swagger, err := openapi3.NewLoader().LoadFromFile("docs/openapi.yaml")
	if err != nil {
		return nil, err
	}
	r.Use(middleware.OapiRequestValidatorWithOptions(swagger, &middleware.Options{
		DoNotValidateServers: true,
		Prefix:               "/api/v1",
	}))
	HandlerFromMuxWithBaseURL(Unimplemented{}, r, "/api/v1")

	return &http.Server{Handler: r}, nil
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			slog.Info("HTTP request",
				"method", r.Method,
				"path", r.URL.Path,
				"duration", time.Since(start),
			)
		}()
		next.ServeHTTP(w, r)
	})
}
