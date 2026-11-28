package store

import _ "embed"

const marketSchemaVersion = 1

//go:embed sql/schema.sql
var marketSchema string
