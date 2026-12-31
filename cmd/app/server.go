package app

import (
	"context"
	"net/http"

	"github.com/alicetotvs/planetapi/internal/planet"
)

func NewServer(ctx context.Context, handler planet.StrictServerInterface) (*http.Server, error) {
	r, err := planet.NewRouter(ctx, handler)
	if err != nil {
		return nil, err
	}

	return &http.Server{Handler: r}, nil
}
