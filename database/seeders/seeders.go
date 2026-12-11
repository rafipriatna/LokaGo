package seeders

import "github.com/lokago/lokago/pkg/database/seed"

func All() []seed.Seeder {
	return []seed.Seeder{
		UserSeeder{},
	}
}
