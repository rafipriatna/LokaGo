package module

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/lokago/lokago/pkg/database/migrate"
	"github.com/lokago/lokago/pkg/database/seed"
)

// Registry holds modules and validates their dependency graph.
type Registry struct {
	modules []Module
	infos   map[string]Info
	enabled map[string]bool
}

// NewRegistry creates an empty module registry.
func NewRegistry() *Registry {
	return &Registry{infos: map[string]Info{}, enabled: map[string]bool{}}
}

// SetEnabled sets whether a module is enabled. Unknown modules are ignored until registered.
func (r *Registry) SetEnabled(name string, enabled bool) {
	r.enabled[name] = enabled
}

// Register adds modules to the registry.
func (r *Registry) Register(mods ...Module) error {
	for _, m := range mods {
		if m == nil {
			return fmt.Errorf("module: nil module")
		}
		name := strings.TrimSpace(m.Name())
		if name == "" {
			return fmt.Errorf("module: empty module name")
		}
		if _, exists := r.infos[name]; exists {
			return fmt.Errorf("module: duplicate module %q", name)
		}
		enabled := true
		if v, ok := r.enabled[name]; ok {
			enabled = v
		}
		info := Info{Name: name, Enabled: enabled}
		if d, ok := m.(Describer); ok {
			info.Description = d.Description()
		}
		if d, ok := m.(Depender); ok {
			info.DependsOn = append([]string{}, d.DependsOn()...)
		}
		r.infos[name] = info
		r.modules = append(r.modules, m)
	}
	r.RebuildEnabled()
	return nil
}

// RebuildEnabled filters active modules based on enabled flags.
func (r *Registry) RebuildEnabled() {
	filtered := make([]Module, 0, len(r.modules))
	for _, m := range r.modules {
		info := r.infos[m.Name()]
		if enabled, ok := r.enabled[m.Name()]; ok {
			info.Enabled = enabled
		}
		r.infos[m.Name()] = info
		if info.Enabled {
			filtered = append(filtered, m)
		}
	}
	r.modules = filtered
}

func (r *Registry) Modules() []Module { return append([]Module{}, r.modules...) }

func (r *Registry) AllInfos() []Info { return r.Infos() }

func (r *Registry) Infos() []Info {
	out := make([]Info, 0, len(r.infos))
	for _, v := range r.infos {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (r *Registry) Validate() error {
	for name, info := range r.infos {
		if !info.Enabled {
			continue
		}
		for _, dep := range info.DependsOn {
			depInfo, ok := r.infos[dep]
			if !ok {
				return fmt.Errorf("module %q depends on unknown module %q", name, dep)
			}
			if !depInfo.Enabled {
				return fmt.Errorf("module %q depends on disabled module %q", name, dep)
			}
		}
	}
	_, err := r.TopologicalOrder()
	return err
}

func (r *Registry) TopologicalOrder() ([]Module, error) {
	byName := map[string]Module{}
	for _, m := range r.modules {
		byName[m.Name()] = m
	}
	indegree := map[string]int{}
	edges := map[string][]string{}
	for name := range byName {
		indegree[name] = 0
	}
	for name, info := range r.infos {
		if !info.Enabled {
			continue
		}
		for _, dep := range info.DependsOn {
			edges[dep] = append(edges[dep], name)
			indegree[name]++
		}
	}
	queue := []string{}
	for _, m := range r.modules {
		if indegree[m.Name()] == 0 {
			queue = append(queue, m.Name())
		}
	}
	var order []Module
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		order = append(order, byName[n])
		for _, dep := range edges[n] {
			indegree[dep]--
			if indegree[dep] == 0 {
				queue = append(queue, dep)
			}
		}
	}
	if len(order) != len(r.modules) {
		cycle := findCycle(r.infos)
		if cycle != "" {
			return nil, fmt.Errorf("module dependency cycle: %s", cycle)
		}
		return nil, fmt.Errorf("module dependency cycle detected")
	}
	return order, nil
}

func findCycle(infos map[string]Info) string {
	const (
		unvisited = 0
		visiting  = 1
		done      = 2
	)
	state := map[string]int{}
	stack := []string{}
	var cycle string
	var dfs func(string) bool
	dfs = func(n string) bool {
		state[n] = visiting
		stack = append(stack, n)
		for _, dep := range infos[n].DependsOn {
			switch state[dep] {
			case unvisited:
				if dfs(dep) {
					return true
				}
			case visiting:
				idx := 0
				for i, v := range stack {
					if v == dep {
						idx = i
						break
					}
				}
				cycle = strings.Join(append(stack[idx:], dep), " -> ")
				return true
			}
		}
		stack = stack[:len(stack)-1]
		state[n] = done
		return false
	}
	names := make([]string, 0, len(infos))
	for n := range infos {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if state[n] == unvisited {
			if dfs(n) {
				return cycle
			}
		}
	}
	return cycle
}

// RegisterAll registers all modules in dependency order.
func (r *Registry) RegisterAll(app App) error {
	order, err := r.TopologicalOrder()
	if err != nil {
		return err
	}
	for _, m := range order {
		if reg, ok := m.(Registrar); ok {
			if err := reg.Register(app); err != nil {
				return fmt.Errorf("module %q register: %w", m.Name(), err)
			}
		}
	}
	return nil
}

// BootAll boots all modules in dependency order.
func (r *Registry) BootAll(app App) error {
	order, err := r.TopologicalOrder()
	if err != nil {
		return err
	}
	for _, m := range order {
		if b, ok := m.(Booter); ok {
			if err := b.Boot(app); err != nil {
				return fmt.Errorf("module %q boot: %w", m.Name(), err)
			}
		}
	}
	return nil
}

// MountRoutes mounts routes for all modules in dependency order.
func (r *Registry) MountRoutes(app App) error {
	order, err := r.TopologicalOrder()
	if err != nil {
		return err
	}
	for _, m := range order {
		if rp, ok := m.(RouteProvider); ok {
			if err := rp.Routes(app); err != nil {
				return fmt.Errorf("module %q routes: %w", m.Name(), err)
			}
		}
	}
	return nil
}

// Boot registers and boots modules in dependency order.
// Kept for backward compatibility; prefer RegisterAll/BootAll/MountRoutes.
func (r *Registry) Boot(app App) error {
	if err := r.RegisterAll(app); err != nil {
		return err
	}
	if err := r.BootAll(app); err != nil {
		return err
	}
	return r.MountRoutes(app)
}

func (r *Registry) Shutdown(ctx context.Context) error {
	order, err := r.TopologicalOrder()
	if err != nil {
		order = r.modules
	}
	var errs []error
	for i := len(order) - 1; i >= 0; i-- {
		m := order[i]
		if s, ok := m.(Shutdowner); ok {
			if err := s.Shutdown(ctx); err != nil {
				errs = append(errs, fmt.Errorf("module %q shutdown: %w", m.Name(), err))
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}
	return nil
}

func (r *Registry) Migrations() []migrate.Migration {
	var out []migrate.Migration
	for _, m := range r.modules {
		if mp, ok := m.(MigrationProvider); ok {
			out = append(out, mp.Migrations()...)
		}
	}
	return out
}

func (r *Registry) Seeders() []seed.Seeder {
	var out []seed.Seeder
	for _, m := range r.modules {
		if sp, ok := m.(SeederProvider); ok {
			out = append(out, sp.Seeders()...)
		}
	}
	return out
}
