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
	"github.com/google/uuid"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewServer(openAPIFile string) (*http.Server, error) {
	swagger, err := openapi3.NewLoader().LoadFromFile(openAPIFile)
	if err != nil {
		return nil, err
	}
	r := newRouter(swagger)
	setServerHandler(r)

	return &http.Server{Handler: r}, nil
}

func setServerHandler(router chi.Router) {
	// sHandler is the implementation of StrictServerInterface
	routerHandler := NewStrictHandlerWithOptions(sHandler{}, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeStrictError(w, r, http.StatusBadRequest, schemaErrorCode, err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeStrictError(w, r, http.StatusInternalServerError, internalErrorCode, err.Error())
		}})
	HandlerFromMuxWithBaseURL(routerHandler, router, basePath)
}

func newRouter(swagger *openapi3.T) chi.Router {
	r := chi.NewRouter()
	r.Use(requestLogger)
	if swagger != nil {
		r.Use(middleware.OapiRequestValidatorWithOptions(swagger, &middleware.Options{
			DoNotValidateServers: true,
			ErrorHandlerWithOpts: func(_ context.Context, err error, w http.ResponseWriter, req *http.Request, opts middleware.ErrorHandlerOpts) {
				writeStrictError(w, req, opts.StatusCode, schemaErrorCode, err.Error())
			},
			Prefix: basePath,
		}))
	}

	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		traceID := r.Header.Get("X-Trace-ID")

		defer func() {
			attrs := make([]any, 0, 10)
			if traceID != "" {
				attrs = append(attrs, "trace_id", traceID)
			}
			attrs = append(attrs,
				"request_id", requestID,
				"method", r.Method,
				"path", r.URL.Path,
				"duration_ms", float64(time.Since(start))/float64(time.Millisecond),
			)
			slog.InfoContext(r.Context(), "HTTP request", attrs...)
		}()
		next.ServeHTTP(w, r)
	})
}

func writeStrictError(w http.ResponseWriter, req *http.Request, statusCode int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(Error{
		Code:    code,
		Message: message,
	}); err != nil {
		slog.ErrorContext(req.Context(), "failed to encode strict handler error", "error", err)
	}
}
