package store

import _ "embed"

//go:embed sql/schema.sql
var pollingSchema string
