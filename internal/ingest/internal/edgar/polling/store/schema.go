package store

import _ "embed"

const pollingSchemaVersion = 1

//go:embed sql/schema.sql
var pollingSchema string
