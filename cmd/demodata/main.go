// Command demodata generates public synthetic fixtures without credentials or network I/O.
package main

import (
	"context"
	"encoding/json"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	"os"
	"time"
)

func main() {
	if err := generate(); err != nil {
		panic(err)
	}
}
func generate() error {
	scenarios := []struct {
		Snapshot live.Snapshot    `json:"snapshot"`
		Series   live.DayResponse `json:"series"`
	}{}
	for _, profile := range []sim.Profile{sim.Gap, sim.Night} {
		now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
		if profile == sim.Night {
			now = now.Add(9 * time.Hour)
		}
		simulator, err := sim.New(sim.Config{Profile: profile, Seed: 42, Now: now})
		if err != nil {
			return err
		}
		ctx := context.Background()
		installations, err := simulator.ListInstallations(ctx, provider.Conditional{})
		if err != nil {
			return err
		}
		id := installations.Items[0].ID
		data, err := simulator.Now(ctx, id, provider.Conditional{})
		if err != nil {
			return err
		}
		q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: "2026-06-15", Resolution: "60m"}
		history, err := simulator.History(ctx, id, q, provider.Conditional{})
		if err != nil {
			return err
		}
		from, _, err := provider.Bounds(q)
		if err != nil {
			return err
		}
		scenarios = append(scenarios, struct {
			Snapshot live.Snapshot    `json:"snapshot"`
			Series   live.DayResponse `json:"series"`
		}{live.SnapshotFromData(id, data), live.DaySeries(history, []string{"pv", "total_load", "grid_import", "grid_export"}, from, now)})
	}
	data, err := json.MarshalIndent(scenarios, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("web/src/demo/data.json", append(data, '\n'), 0644)
}
