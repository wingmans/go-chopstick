package register

import _ "embed"

const schemaVersion = 1

//go:embed sql/schema.sql
var schema string
