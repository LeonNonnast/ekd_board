package kpi

import (
	"sort"
	"strconv"
)

// Explanation contains plain public copy; expressions are never sent to browsers.
type Explanation struct {
	Name        string `json:"name"`
	Meaning     string `json:"meaning"`
	Calculation string `json:"calculation"`
	Limitations string `json:"limitations"`
}

type PublicDefinition struct {
	Thresholds       Thresholds             `json:"thresholds"`
	ID               string                 `json:"id"`
	Version          string                 `json:"version"`
	Hash             string                 `json:"hash"`
	Status           string                 `json:"status"`
	Unit             string                 `json:"unit"`
	RequiredChannels []string               `json:"requiredChannels"`
	Explanations     map[string]Explanation `json:"explanations"`
	Explanation      Explanation            `json:"explanation"`
}

func (c *Catalog) Inputs(key string) map[string]Input {
	out := map[string]Input{}
	nodes, err := c.closure(key)
	if err != nil {
		return out
	}
	for _, n := range nodes {
		for _, in := range n.def.Inputs {
			out[in.Channel] = in
		}
	}
	return out
}

func (c *Catalog) Public(key, language string) PublicDefinition {
	n := c.definitions[key]
	if n == nil {
		return PublicDefinition{}
	}
	d := n.def
	explanations := map[string]Explanation{}
	for _, lang := range []string{"de", "en"} {
		explanations[lang] = Explanation{Name: d.Name[lang], Meaning: d.Explain.Was[lang], Calculation: d.Explain.Wie[lang], Limitations: d.Explain.Completeness[lang]}
	}
	if language != "en" {
		language = "de"
	}
	channels := []string{}
	for ch := range c.Inputs(key) {
		channels = append(channels, ch)
	}
	sort.Strings(channels)
	return PublicDefinition{d.Thresholds, d.ID, strconv.Itoa(d.Version), d.hash, d.Status, d.Result.Unit, channels, explanations, explanations[language]}
}

func (c *Catalog) Role(key string) string {
	if n := c.definitions[key]; n != nil {
		return n.def.Role
	}
	return ""
}

// DefaultThresholds returns a copy of the active definition's defaults.
func (c *Catalog) DefaultThresholds(key string) Thresholds {
	if n := c.definitions[key]; n != nil {
		return n.def.Thresholds
	}
	return Thresholds{}
}
