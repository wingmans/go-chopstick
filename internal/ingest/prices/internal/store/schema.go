package store

import _ "embed"

const marketSchemaVersion = 1

//go:embed sql/schema.sql
var marketSchema string

//go:embed sql/bar_details.sql
var barDetailsSchema string
