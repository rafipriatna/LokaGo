package providers

import (
	"fmt"
	"strings"

	"github.com/lokago/lokago/pkg/auth"
	"github.com/lokago/lokago/pkg/auth/session"
	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/database"
	"github.com/lokago/lokago/pkg/logging"
	"github.com/lokago/lokago/pkg/provider"
)

type SecurityProvider struct{}

type secApp interface {
	ConfigTyped() *config.Config
	ContainerTyped() *container.Container
	LoggerTyped() logging.Logger
}

func (SecurityProvider) Register(p provider.App) error {
	a, ok := p.(secApp)
	if !ok {
		return fmt.Errorf("security provider: app does not expose typed config/container/logger")
	}
	cfg := a.ConfigTyped()
	if cfg == nil {
		return nil
	}

	rbac := auth.NewRBAC()
	// Default role permissions (can be overridden by wiring in app code).
	rbac.GrantPermission("admin", "*")
	rbac.GrantPermission("user", "users.read")

	// Optional bootstrap assignments: auth.bootstrap_admin_subjects="1,2,3"
	raw := config.Get[string](cfg, "auth.bootstrap_admin_subjects")
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		rbac.AssignRole(s, "admin")
	}
	container.Instance[*auth.RBAC](a.ContainerTyped(), rbac)

	// Auth/session store binding (DB-backed when db.enabled=true; in-memory fallback).
	if config.Get[bool](cfg, "auth.session.enabled") || config.Get[bool](cfg, "auth.enabled") {
		var store session.Store
		if db, err := container.Resolve[*database.DB](a.ContainerTyped()); err == nil && db != nil {
			store = session.NewDBStore(db)
		} else {
			store = session.NewMemoryStore()
		}
		container.Instance[session.Store](a.ContainerTyped(), store)
	}

	if config.Get[bool](cfg, "auth.enabled") {
		secret := strings.TrimSpace(config.Get[string](cfg, "auth.jwt_secret"))
		secrets := map[string][]byte{}
		if m := config.Get[map[string]any](cfg, "auth.jwt_secrets"); len(m) > 0 {
			for k, v := range m {
				if sv, ok := v.(string); ok && strings.TrimSpace(sv) != "" {
					if len(strings.TrimSpace(sv)) < 16 {
						return fmt.Errorf("security: auth.jwt_secrets[%s] must be at least 16 characters", k)
					}
					secrets[k] = []byte(strings.TrimSpace(sv))
				}
			}
		}
		if secret == "" && len(secrets) == 0 {
			return fmt.Errorf("security: auth.enabled is true but no jwt secret configured (auth.jwt_secret or auth.jwt_secrets)")
		}
		if secret != "" && len(secret) < 16 {
			return fmt.Errorf("security: auth.jwt_secret must be at least 16 characters")
		}
		active := strings.TrimSpace(config.Get[string](cfg, "auth.jwt_active_kid"))
		if len(secrets) > 0 && active != "" {
			if _, ok := secrets[active]; !ok {
				return fmt.Errorf("security: auth.jwt_active_kid %q not found in auth.jwt_secrets", active)
			}
		}
		container.Instance[auth.KeySet](a.ContainerTyped(), auth.KeySet{Active: active, Secrets: secrets})
	}

	return nil
}

func (SecurityProvider) Boot(_ provider.App) error { return nil }
