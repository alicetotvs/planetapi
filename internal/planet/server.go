//go:generate go run github.com/cloud104/oapi-codegen/cmd/oapi-codegen@latest --config=../../docs/server.cfg.yaml ../../docs/openapi.yaml
package planet

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewServer() (*http.Server, error) {
	swagger, err := openapi3.NewLoader().LoadFromFile("docs/openapi.yaml")
	if err != nil {
		return nil, err
	}
	r := newRouter(swagger)

	return &http.Server{Handler: r}, nil
}

func newRouter(swagger *openapi3.T) chi.Router {
	r := chi.NewRouter()
	r.Use(requestLogger)
	if swagger != nil {
		r.Use(middleware.OapiRequestValidatorWithOptions(swagger, &middleware.Options{
			DoNotValidateServers: true,
			Prefix:               "/api/v1",
			ErrorHandlerWithOpts: func(_ context.Context, err error, w http.ResponseWriter, req *http.Request, opts middleware.ErrorHandlerOpts) {
				writeValidationError(w, req, err.Error(), opts.StatusCode)
			},
		}))
	}
	HandlerFromMuxWithBaseURL(Unimplemented{}, r, "/api/v1")

	return r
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

func writeValidationError(w http.ResponseWriter, req *http.Request, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(Error{
		Code:    "SCHEMA_ERROR",
		Message: message,
	}); err != nil {
		slog.ErrorContext(req.Context(), "failed to encode request validation error", "error", err)
	}
}
