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

	"github.com/alicetotvs/planetapi/internal/planet/middleware"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	httpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewRouter(ctx context.Context, handler StrictServerInterface) (chi.Router, error) {
	r := chi.NewRouter()

	err := setMiddlewares(r)
	if err != nil {
		return r, err
	}

	registerRoutes(r, handler)
	return r, nil
}

func setMiddlewares(r *chi.Mux)  error {
	r.Use(middleware.RequestLogger)

	swagger, err := openapi3.NewLoader().LoadFromFile("docs/openapi.yaml")
	if err != nil {
		return err
	}
	if swagger != nil {
		apiKey := os.Getenv(apiKeyEnvVar)
		if apiKey == "" {
			return fmt.Errorf("%s must be configured", apiKeyEnvVar)
		}
		options := &httpmiddleware.Options{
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
			ErrorHandlerWithOpts: func(_ context.Context, err error, w http.ResponseWriter, req *http.Request, opts httpmiddleware.ErrorHandlerOpts) {
				code := schemaErrorCode
				if opts.StatusCode == http.StatusUnauthorized {
					code = authenticationErrorCode
				}
				writeStrictError(w, req, opts.StatusCode, code, err.Error())
			},
			Prefix: basePath,
		}
		r.Use(httpmiddleware.OapiRequestValidatorWithOptions(swagger, options))
	}
	return nil
}

func registerRoutes(router chi.Router, handler StrictServerInterface) {
	routerHandler := NewStrictHandlerWithOptions(handler, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeStrictError(w, r, http.StatusBadRequest, schemaErrorCode, err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeStrictError(w, r, http.StatusInternalServerError, internalErrorCode, err.Error())
		},
	})
	HandlerFromMuxWithBaseURL(routerHandler, router, basePath)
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
