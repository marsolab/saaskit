// Package api wires the saaskit HTTP and gRPC listeners together into a
// single server.
package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/cors"
	"github.com/heartwilltell/hc"
	"github.com/marsolab/servekit"
	"github.com/marsolab/servekit/authkit/oauthkit/clerk"
	"github.com/marsolab/servekit/grpckit"
	"github.com/marsolab/servekit/httpkit"

	"github.com/marsolab/saaskit/back/internal/config"
)

const clerkRequestTimeout = 10 * time.Second

// New creates a new API server.
func New(cfg *config.Config, logger *slog.Logger) (servekit.Listener, error) {
	checker := hc.NewMultiServiceChecker(hc.NewServiceReport())
	server := servekit.NewServer(logger)

	listenerHTTP, err := httpkit.NewListenerHTTP(cfg.Addr,
		httpkit.WithLogger(logger),
		httpkit.WithMetrics(),
		httpkit.WithHealthCheck(
			httpkit.HealthChecker(checker),
			httpkit.HealthCheckReportHTML(),
		),
		httpkit.WithGlobalMiddlewares(
			httpkit.RecoveryMiddleware(),
			httpkit.MetricsMiddleware(),
			httpkit.LoggingMiddleware(logger),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create HTTP listener: %w", err)
	}

	if cfg.ClerkSecretKey != "" {
		origin, err := url.Parse(cfg.FrontendOrigin)
		if err != nil {
			return nil, errors.New("invalid FRONTEND_ORIGIN")
		}

		if cfg.FrontendOrigin != origin.Scheme+"://"+origin.Host || (origin.Scheme != "http" && origin.Scheme != "https") ||
			origin.Hostname() == "" || strings.Contains(cfg.FrontendOrigin, "*") {
			return nil, errors.New("FRONTEND_ORIGIN must be an exact HTTP or HTTPS origin")
		}

		client, err := clerk.NewClient(clerk.Config{
			SecretKey:         cfg.ClerkSecretKey,
			AuthorizedParties: []string{cfg.FrontendOrigin},
			HTTPClient:        &http.Client{Timeout: clerkRequestTimeout},
		})
		if err != nil {
			return nil, fmt.Errorf("configure Clerk: %w", err)
		}

		listenerHTTP.Mount("/v1/auth", authRoutes(client), httpkit.CORSMiddleware(cors.Options{
			AllowedOrigins: []string{cfg.FrontendOrigin},
			AllowedMethods: []string{http.MethodGet},
			AllowedHeaders: []string{"Authorization"},
		}))
	} else {
		logger.Warn("CLERK_SECRET_KEY is missing, authentication routes are disabled")
	}

	server.RegisterListener("http", listenerHTTP)

	listenerGRPC, err := grpckit.NewListenerGRPC(cfg.AddrGRPC,
		grpckit.WithLogger(logger),
		grpckit.WithUnaryInterceptors(
			grpckit.LoggingInterceptor(logger),
			grpckit.MetricsInterceptor(),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create gRPC listener: %w", err)
	}

	server.RegisterListener("grpc", listenerGRPC)

	return server, nil
}
