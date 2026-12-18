package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed awards.json
var awardsJSON []byte

// AwardPreset defines the Douban URL pattern and metadata for a known award.
type AwardPreset struct {
	Name          string `json:"name"`
	Country       string `json:"country"`
	URLTemplate   string `json:"url_template"`
	LatestEdition string `json:"latest_edition"`
	LatestYear    int    `json:"latest_year"`
}

// BuildURL formats the Douban award URL for the given edition number.
func (p AwardPreset) BuildURL(edition string) string {
	num := strings.TrimRight(strings.TrimSpace(edition), "stndrdthSTNDRDTH")
	if num == "" {
		return strings.ReplaceAll(p.URLTemplate, "/%s", "")
	}
	return fmt.Sprintf(p.URLTemplate, num)
}

// AwardPresetsList preserves the ordered list of presets from awards.json.
var AwardPresetsList []AwardPreset

// AwardPresets maps canonical English award names to their Douban URL patterns.
var AwardPresets = map[string]AwardPreset{}

func init() {
	if err := json.Unmarshal(awardsJSON, &AwardPresetsList); err != nil {
		panic(fmt.Errorf("parse embedded awards.json: %w", err))
	}
	for _, p := range AwardPresetsList {
		AwardPresets[p.Name] = p
	}
}
