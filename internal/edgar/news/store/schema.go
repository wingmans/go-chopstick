package store

import _ "embed"

const newsSchemaVersion = 1

//go:embed sql/schema.sql
var newsSchema string
