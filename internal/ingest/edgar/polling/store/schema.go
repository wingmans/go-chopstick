package store

import _ "embed"

const pollingSchemaVersion = 2

//go:embed sql/schema.sql
var pollingSchema string
