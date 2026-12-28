//go:generate go run github.com/cloud104/oapi-codegen/cmd/oapi-codegen@latest --config=../../docs/server.cfg.yaml ../../docs/openapi.yaml
package planet

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewServer(openAPIFile string) (*http.Server, error) {
	apiKey := os.Getenv(apiKeyEnvVar)
	if apiKey == "" {
		return nil, fmt.Errorf("%s must be configured", apiKeyEnvVar)
	}

	swagger, err := openapi3.NewLoader().LoadFromFile(openAPIFile)
	if err != nil {
		return nil, err
	}
	r := newRouter(swagger, apiKey)
	setServerHandler(r)

	return &http.Server{Handler: r}, nil
}

func newRouter(swagger *openapi3.T, apiKey string) chi.Router {
	r := chi.NewRouter()
	r.Use(requestLogger)
	if swagger != nil {
		r.Use(middleware.OapiRequestValidatorWithOptions(swagger, &middleware.Options{
			DoNotValidateServers: true,
			Options: openapi3filter.Options{
				AuthenticationFunc: func(_ context.Context, input *openapi3filter.AuthenticationInput) error {
					if input.SecuritySchemeName != "apiSecurityKey" {
						return errors.New("unsupported security scheme")
					}

					values := input.RequestValidationInput.Request.Header.Values(apiKeyHeader)
					if len(values) != 1 || subtle.ConstantTimeCompare([]byte(values[0]), []byte(apiKey)) != 1 {
						return errors.New("invalid API key")
					}
					return nil
				},
			},
			ErrorHandlerWithOpts: func(_ context.Context, err error, w http.ResponseWriter, req *http.Request, opts middleware.ErrorHandlerOpts) {
				code := schemaErrorCode
				if opts.StatusCode == http.StatusUnauthorized {
					code = authenticationErrorCode
				}
				writeStrictError(w, req, opts.StatusCode, code, err.Error())
			},
			Prefix: basePath,
		}))
	}

	return r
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

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		traceID := r.Header.Get("X-Trace-ID")
		rw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		defer func() {
			attrs := make([]any, 0, 10)
			if traceID != "" {
				attrs = append(attrs, "trace_id", traceID)
			}
			attrs = append(attrs,
				"request_id", requestID,
				"method", r.Method,
				"path", r.URL.Path,
				"status_code", rw.statusCode,
				"duration_ms", float64(time.Since(start))/float64(time.Millisecond),
			)
			slog.InfoContext(r.Context(), "HTTP request", attrs...)
		}()
		next.ServeHTTP(rw, r)
	})
}

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (w *statusResponseWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.statusCode = statusCode
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *statusResponseWriter) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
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
