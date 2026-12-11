package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/database"
	"github.com/lokago/lokago/pkg/database/migrate"
	"github.com/lokago/lokago/pkg/database/seed"
	lokagohttp "github.com/lokago/lokago/pkg/http"
	"github.com/lokago/lokago/pkg/logging"
	"github.com/lokago/lokago/pkg/module"
	"github.com/lokago/lokago/pkg/observability"
	"github.com/lokago/lokago/pkg/provider"
	"github.com/lokago/lokago/pkg/support/dotenv"
)

// Application is the LokaGo application container and lifecycle owner.
type Application struct {
	mu sync.RWMutex

	config    *config.Config
	container *container.Container
	logger    logging.Logger
	modules   *module.Registry
	providers []provider.Provider
	health    *observability.Health

	router     http.Handler
	httpServer *http.Server

	configDir string
	envFile   string
	booted    bool

	shutdownTimeout time.Duration
}

// Option configures the application.
type Option func(*Application)

func WithConfig(dir string) Option       { return func(a *Application) { a.configDir = dir } }
func WithEnv(path string) Option         { return func(a *Application) { a.envFile = path } }
func WithLogger(l logging.Logger) Option { return func(a *Application) { a.logger = l } }
func WithShutdownTimeout(d time.Duration) Option {
	return func(a *Application) { a.shutdownTimeout = d }
}

// New creates a new LokaGo application.
func New(opts ...Option) *Application {
	a := &Application{
		config:          config.New(),
		container:       container.New(),
		logger:          logging.Default(),
		modules:         module.NewRegistry(),
		health:          observability.NewHealth(),
		configDir:       "config",
		envFile:         ".env",
		shutdownTimeout: 10 * time.Second,
	}
	for _, opt := range opts {
		opt(a)
	}
	container.Instance[*config.Config](a.container, a.config)
	container.Instance[*container.Container](a.container, a.container)
	container.Instance[logging.Logger](a.container, a.logger)
	container.Instance[*Application](a.container, a)
	container.Instance[*observability.Health](a.container, a.health)
	return a
}

func (a *Application) Config() *config.Config               { return a.config }
func (a *Application) ConfigTyped() *config.Config          { return a.config }
func (a *Application) Container() *container.Container      { return a.container }
func (a *Application) ContainerTyped() *container.Container { return a.container }
func (a *Application) Logger() logging.Logger               { return a.logger }
func (a *Application) LoggerTyped() logging.Logger          { return a.logger }
func (a *Application) Router() *lokagohttp.Router           { return a.RouterTyped() }
func (a *Application) Health() *observability.Health        { return a.health }

func (a *Application) SetRouter(h http.Handler) { a.mu.Lock(); a.router = h; a.mu.Unlock() }

// Register registers modules and/or providers.
func (a *Application) Register(items ...any) error {
	for _, item := range items {
		switch v := item.(type) {
		case module.Module:
			if err := a.modules.Register(v); err != nil {
				return err
			}
		case provider.Provider:
			a.providers = append(a.providers, v)
		case []module.Module:
			for _, m := range v {
				if err := a.modules.Register(m); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("app: unsupported registration type %T", item)
		}
	}
	return nil
}

func (a *Application) RegisterProvider(p provider.Provider) { a.providers = append(a.providers, p) }

// Boot loads configuration, validates modules, registers and boots providers/modules.
func (a *Application) Boot() error {
	a.mu.Lock()
	if a.booted {
		a.mu.Unlock()
		return nil
	}
	a.mu.Unlock()

	if err := dotenv.Load(a.envFile); err != nil {
		return fmt.Errorf("app: load env: %w", err)
	}
	cfg, err := config.Load(a.configDir)
	if err != nil {
		return err
	}
	a.config = cfg
	container.Instance[*config.Config](a.container, a.config)

	level := config.Get[string](a.config, "app.log_level")
	format := config.Get[string](a.config, "app.log_format")
	if level != "" || format != "" {
		if level == "" {
			level = "info"
		}
		if format == "" {
			format = "text"
		}
		a.logger = logging.New(logging.Config{Level: level, Format: format})
		container.Instance[logging.Logger](a.container, a.logger)
	}
	if timeout := config.Get[int](a.config, "app.shutdown_timeout_seconds"); timeout > 0 {
		a.shutdownTimeout = time.Duration(timeout) * time.Second
	}

	// Apply module enable/disable config: modules.<name>.enabled
	for _, info := range a.modules.Infos() {
		key := "modules." + info.Name + ".enabled"
		if v, ok := config.Lookup[bool](a.config, key); ok {
			a.modules.SetEnabled(info.Name, v)
		}
	}
	a.modules.RebuildEnabled()

	if err := a.modules.Validate(); err != nil {
		return err
	}

	// 1) Register providers (config/logging dependent bindings).
	for _, p := range a.providers {
		if err := p.Register(a); err != nil {
			return fmt.Errorf("app: provider register: %w", err)
		}
	}
	// 2) Register modules (bind constructors/services).
	if err := a.modules.RegisterAll(a); err != nil {
		return err
	}
	// 3) Boot providers (infra like DB/security). Must happen before module boot/routes
	// so module services can resolve infrastructure dependencies.
	for _, p := range a.providers {
		if err := p.Boot(a); err != nil {
			return fmt.Errorf("app: provider boot: %w", err)
		}
	}
	// 4) Boot modules.
	if err := a.modules.BootAll(a); err != nil {
		return err
	}
	// 5) Mount module routes after infra + boot are ready.
	if err := a.modules.MountRoutes(a); err != nil {
		return err
	}

	a.mu.Lock()
	a.booted = true
	a.mu.Unlock()
	a.health.SetReady(true)
	a.logger.Info("application booted", "modules", len(a.modules.Modules()))
	return nil
}

// Listen starts the HTTP server and blocks until shutdown.
func (a *Application) Listen(addr string) error {
	if !a.booted {
		if err := a.Boot(); err != nil {
			return err
		}
	}
	a.mu.RLock()
	h := a.router
	a.mu.RUnlock()
	if h == nil {
		h = a.RouterTyped()
	}
	readHeader := 5 * time.Second
	readTimeout := 30 * time.Second
	writeTimeout := 30 * time.Second
	idleTimeout := 120 * time.Second
	if v := config.Get[int](a.config, "http.read_header_timeout_seconds"); v > 0 {
		readHeader = time.Duration(v) * time.Second
	}
	if v := config.Get[int](a.config, "http.read_timeout_seconds"); v > 0 {
		readTimeout = time.Duration(v) * time.Second
	}
	if v := config.Get[int](a.config, "http.write_timeout_seconds"); v > 0 {
		writeTimeout = time.Duration(v) * time.Second
	}
	if v := config.Get[int](a.config, "http.idle_timeout_seconds"); v > 0 {
		idleTimeout = time.Duration(v) * time.Second
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: readHeader,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	a.mu.Lock()
	a.httpServer = srv
	a.mu.Unlock()

	errCh := make(chan error, 1)
	go func() {
		a.logger.Info("http server listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-quit:
		a.logger.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
	defer cancel()
	return a.Shutdown(ctx)
}

// Shutdown gracefully stops the server and modules.
func (a *Application) Shutdown(ctx context.Context) error {
	a.health.SetReady(false)
	a.mu.RLock()
	srv := a.httpServer
	a.mu.RUnlock()
	var errs []error
	if srv != nil {
		if err := srv.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("http shutdown: %w", err))
		}
	}
	if err := a.modules.Shutdown(ctx); err != nil {
		errs = append(errs, err)
	}
	// Close DB if registered.
	if db, err := container.Resolve[*database.DB](a.container); err == nil && db != nil {
		if err := db.Close(); err != nil {
			errs = append(errs, fmt.Errorf("db close: %w", err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("shutdown: %v", errs)
	}
	a.logger.Info("application stopped")
	return nil
}

func (a *Application) Modules() []module.Info { return a.modules.Infos() }

var _ module.App = (*Application)(nil)
var _ provider.App = (*Application)(nil)

func (a *Application) Migrations() []migrate.Migration { return a.modules.Migrations() }
func (a *Application) Seeders() []seed.Seeder          { return a.modules.Seeders() }
