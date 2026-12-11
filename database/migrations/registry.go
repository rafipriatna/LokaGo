package migrations

import "github.com/lokago/lokago/pkg/database/migrate"

var extra []migrate.Migration

// Register adds migrations (used by modules).
func Register(m ...migrate.Migration) {
	extra = append(extra, m...)
}

// All returns core + registered module migrations.
func All() []migrate.Migration {
	out := []migrate.Migration{
		CreateUsersTable{},
	}
	out = append(out, extra...)
	return out
}
