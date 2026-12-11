package database

// Postgres driver is registered when this package is imported by an app that needs it.
// To enable Postgres, add:
//   _ "github.com/jackc/pgx/v5/stdlib"
// and set db.driver=pgx (or postgres) with a Postgres DSN.
//
// This file intentionally has no mandatory dependency to keep the base lightweight.
