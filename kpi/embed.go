// Package kpi contains the public, synthetic starting definitions. No private data.
package kpi

import "embed"

//go:embed definitions/*.yaml
var Files embed.FS

func Sources() ([][]byte, error) {
	entries, err := Files.ReadDir("definitions")
	if err != nil {
		return nil, err
	}
	sources := make([][]byte, 0, len(entries))
	for _, e := range entries {
		b, err := Files.ReadFile("definitions/" + e.Name())
		if err != nil {
			return nil, err
		}
		sources = append(sources, b)
	}
	return sources, nil
}
