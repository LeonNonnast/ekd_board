//go:build ekdlive

package ekd

import (
	"bufio"
	"context"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

// TestLiveContract is deliberately excluded from normal builds and refuses CI.
// Orchestrator instructions override the task's EKD_LIVE_API_KEY suggestion:
// credentials come ONLY from the approved file, field EKD_TEST_API_KEY.
// Exactly five requests at most, no retries, no raw responses/files/logs.
func TestLiveContract(t *testing.T) {
	if os.Getenv("CI") != "" || os.Getenv("EKD_LIVE_TESTS") != "1" {
		t.Skip("requires local explicit opt-in")
	}
	file, err := os.Open("/home/leonnonnast/.config/ekd_board/test.env")
	if err != nil {
		t.Fatal("approved credential file unavailable")
	}
	defer func() { _ = file.Close() }()
	key := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		line = strings.TrimPrefix(line, "export ")
		name, value, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(name) == "EKD_TEST_API_KEY" {
			key = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	if scanner.Err() != nil || key == "" {
		t.Fatal("approved credential unavailable")
	}
	c := New(key)
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	installations, err := c.ListInstallations(ctx, provider.Conditional{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.KeyInfo(ctx, provider.Conditional{}); err != nil {
		t.Fatal(err)
	}
	id := installations.Items[0].ID
	now, err := c.Now(ctx, id, provider.Conditional{})
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal("timezone unavailable")
	}
	date := time.Now().In(loc).AddDate(0, 0, -1).Format("2006-01-02")
	for _, kind := range []provider.Kind{provider.Work, provider.Power} {
		_, err := c.History(ctx, id, provider.Query{Kind: kind, Scope: provider.Common, Period: provider.Day, LocalDate: date, Resolution: "15m"}, provider.Conditional{})
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Run("battery_direction_in_motion", func(t *testing.T) {
		// With idle optional consumers the house inclusion ambiguity disappears.
		values := map[provider.Channel]float64{}
		for _, s := range now.Series {
			if len(s.Samples) > 0 && s.Samples[0].Value != nil && s.Samples[0].Quality == provider.Complete {
				values[s.Channel] = *s.Samples[0].Value
			}
		}
		for _, ch := range []provider.Channel{provider.PV, provider.House, provider.GridImport, provider.GridExport, provider.BatteryCharge, provider.BatteryDischarge} {
			if _, ok := values[ch]; !ok {
				t.Skip("insufficient measurements for independent direction check")
			}
		}
		if values[provider.Wallbox] != 0 || values[provider.HeatPump] != 0 || values[provider.HeatingRod] != 0 {
			t.Skip("active devices prevent independent direction check")
		}
		battery := values[provider.BatteryDischarge] - values[provider.BatteryCharge]
		if math.Abs(battery) <= 200 {
			t.Skip("battery movement insufficient to confirm direction")
		}
		residual := values[provider.PV] + values[provider.GridImport] - values[provider.GridExport] - values[provider.House]
		// 200 W allows observed coarse 100 W rounding across several channels.
		if math.Abs(residual+battery) > 200 || math.Abs(residual-battery) <= 200 {
			t.Fatal("battery direction assumption unconfirmed by independent power balance")
		}
		if !BatteryPositiveDischarges {
			t.Fatal("contract mapping changed")
		}
	})
}
