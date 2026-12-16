package health

import "context"

// Repository is the data layer: the only part of this module that talks to the database.
type Repository struct{}

// Ping checks that the data store can be reached.
// shortcut: always reports OK because there is no database yet; Nano 1.2 makes this ping PostgreSQL.
func (Repository) Ping(context.Context) error { return nil }
