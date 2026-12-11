package auth

import "sync"

// Gate decides authorization.
type Gate interface {
	Allows(subject string, ability string, resource any) bool
}

// RBAC is a simple role/permission store.
type RBAC struct {
	mu        sync.RWMutex
	rolePerms map[string]map[string]bool
	userRoles map[string]map[string]bool
}

func NewRBAC() *RBAC {
	return &RBAC{rolePerms: map[string]map[string]bool{}, userRoles: map[string]map[string]bool{}}
}

func (r *RBAC) GrantPermission(role, permission string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rolePerms[role] == nil {
		r.rolePerms[role] = map[string]bool{}
	}
	r.rolePerms[role][permission] = true
}

func (r *RBAC) AssignRole(userID, role string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.userRoles[userID] == nil {
		r.userRoles[userID] = map[string]bool{}
	}
	r.userRoles[userID][role] = true
}

func (r *RBAC) Allows(userID string, permission string, _ any) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for role := range r.userRoles[userID] {
		if r.rolePerms[role][permission] || r.rolePerms[role]["*"] {
			return true
		}
	}
	return false
}
