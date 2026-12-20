package rest

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"openappsec.io/errors"
	"openappsec.io/errors/errorloader"
	"openappsec.io/health"
	"openappsec.io/log"
	"openappsec.io/smartsync-shared-files/internal/models"
)

const (
	serverConfBaseKey    = "server"
	serverPortConfKey    = serverConfBaseKey + ".port"
	serverAltPortConfKey = serverConfBaseKey + ".alternative_port"
	serverTimeoutConfKey = serverConfBaseKey + ".timeout"

	errorsConfBaseKey = "errors"
	errorsFilePathKey = errorsConfBaseKey + ".filepath"
	errorsCodeKey     = errorsConfBaseKey + ".code"
)

// Configuration exposes an interface of configuration related actions
// To create mock for unittest please use this command
// mockgen -destination mocks/mock_configurationService.go -package mocks -mock_names Configuration=MockConfigurationService openappsec.io/smartsync-shared-files/internal/app/drivers/http/rest Configuration
type Configuration interface {
	SetMany(ctx context.Context, conf map[string]interface{}) error
	Set(ctx context.Context, key string, value interface{}) error
	Get(key string) interface{}
	GetString(key string) (string, error)
	GetInt(key string) (int, error)
	GetBool(key string) (bool, error)
	GetDuration(key string) (time.Duration, error)
	GetAll() map[string]interface{}
	IsSet(key string) bool
	RegisterHook(key string, hook func(value interface{}) error)
	HealthCheck(ctx context.Context) (string, error)
}

// HealthService exposes an interface of health related actions
// To create mock for unittest please use this command
// mockgen -destination mocks/mock_healthService.go -package mocks -mock_names HealthService=MockHealthService openappsec.io/smartsync-shared-files/internal/app/drivers/http/rest HealthService
type HealthService interface {
	Live() health.LivenessResponse
	Ready(ctx context.Context) health.ReadinessResponse
	AddReadinessChecker(checker health.Checker)
}

// SharedFilesService exposes an interface for demo service operations
// To create mock for unittest please use this command
// mockgen -destination mocks/mock_sharedFilesService.go -package mocks -mock_names SharedFilesService=MockDemoService openappsec.io/smartsync-shared-files/internal/app/drivers/http/rest SharedFilesService
type SharedFilesService interface {
	GetFilesList(ctx context.Context, pathPrefix string) ([]models.FileMetadata, error)
	GetFile(ctx context.Context, pathPrefix string) ([]byte, error)
	PutFile(ctx context.Context, pathPrefix string, content []byte) error
}

// Server http server interface
// To create mock for unittest please use this command
// mockgen -destination mocks/mock_httpServer.go -package mocks -mock_names Server=MockServer openappsec.io/smartsync-shared-files/internal/app/drivers/http/rest Server
type Server interface {
	ListenAndServe() error
	Shutdown(ctx context.Context) error
}

// Adapter server struct type
type Adapter struct {
	server    Server
	altServer Server
	wait      time.Duration
	conf      Configuration

	healthSvc HealthService
	svc       SharedFilesService
}

// NewHTTPAdapter is a rest adapter provider
func NewHTTPAdapter(ctx context.Context, cs Configuration, hs HealthService, ds SharedFilesService) (*Adapter, error) {
	ra := Adapter{
		conf:      cs,
		healthSvc: hs,
		svc:       ds,
	}

	serverTimeout, err := cs.GetDuration(serverTimeoutConfKey)
	if err != nil {
		return nil, err
	}

	ra.wait = serverTimeout
	if serverTimeout <= 0 {
		return nil, errors.New("server.timeout must be positive")
	}
	r := ra.newRouter(ctx)
	server := &http.Server{
		Handler:           r,
		ReadHeaderTimeout: serverTimeout,
	}

	altServer := &http.Server{
		Handler:           r,
		ReadHeaderTimeout: serverTimeout,
	}

	errorsPath, err := cs.GetString(errorsFilePathKey)
	if err != nil {
		return nil, err
	}

	errorsCode, err := cs.GetString(errorsCodeKey)
	if err != nil {
		return nil, err
	}

	// init the error loader singleton
	err = errorloader.Configure(errorsPath, errorsCode)
	if err != nil {
		return nil, err
	}

	port, err := cs.GetInt(serverPortConfKey)
	if err != nil {
		return nil, err
	}

	if port < 1 || port > 65535 {
		return nil, errors.New("server.port must be between 1 and 65535")
	}
	server.Addr = ":" + strconv.Itoa(port)

	ra.server = server

	altPort, err := cs.GetInt(serverAltPortConfKey)
	if err != nil {
		return nil, err
	}

	if altPort < 1 || altPort > 65535 || altPort == port {
		return nil, errors.New("server.alternative_port must be a distinct port between 1 and 65535")
	}
	altServer.Addr = ":" + strconv.Itoa(altPort)

	ra.altServer = altServer

	return &ra, nil
}

// Start REST webserver
func (a *Adapter) Start() error {
	log.WithContext(context.Background()).Infoln("Server is starting...")
	// Main shuts down both listeners on the first failure. Neither sender
	// may block if the other listener fails or shutdown has already started.
	errCh := make(chan error, 2)
	go func() { errCh <- a.server.ListenAndServe() }()
	go func() { errCh <- a.altServer.ListenAndServe() }()
	return <-errCh
}

// Stop closes both listeners to new requests before waiting for active
// requests to finish. Both drains share the caller's deadline.
func (a *Adapter) Stop(ctx context.Context) error {
	log.WithContext(ctx).Infoln("Shutting down server...")
	drain := func(name string, server Server) error {
		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("drain %s listener: %w", name, err)
		}
		return nil
	}
	primary := make(chan error, 1)
	go func() { primary <- drain("primary", a.server) }()
	alternate := drain("alternate", a.altServer)
	return stderrors.Join(<-primary, alternate)
}
