// Package kpicontract embeds the versioned, public KPI structure contract.
package kpicontract

import _ "embed"

// The schema bytes are immutable and shared by every loader.
//
//go:embed definition.schema.json
var schema string

// Schema returns the embedded Draft 2020-12 definition schema.
func Schema() string { return schema }
