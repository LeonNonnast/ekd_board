package kpi

import (
	"context"
	seed "github.com/LeonNonnast/ekd_board/kpi"
	"testing"
)

func TestStartingCatalogVectors(t *testing.T) {
	sources, err := seed.Sources()
	if err != nil {
		t.Fatal(err)
	}
	c, err := Compile(context.Background(), sources)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Definitions()) != 29 {
		t.Fatalf("catalog count: %d", len(c.Definitions()))
	}
	for _, d := range c.Definitions() {
		p := c.Public(Key(d.ID, d.Version), "en")
		if p.Explanation.Name == "" || p.Explanations["de"].Calculation == "" {
			t.Fatal(d)
		}
	}
}
