package fetcher

import (
	"testing"
)

func TestConfig(t *testing.T) {
	cfg := &Config{
		ChannelIDs:     "UC123,UC456",
		PlaylistPrefix: "cortes ",
	}
	
	if cfg.ChannelIDs != "UC123,UC456" {
		t.Errorf("ChannelIDs = %s, want UC123,UC456", cfg.ChannelIDs)
	}
	if cfg.PlaylistPrefix != "cortes " {
		t.Errorf("PlaylistPrefix = %s, want 'cortes '", cfg.PlaylistPrefix)
	}
}

func TestParseChannelIDs(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"UC123,UC456", []string{"UC123", "UC456"}},
		{"UC123, UC456", []string{"UC123", "UC456"}},
		{"UC123", []string{"UC123"}},
		{"", []string{}},
		{"  UC123  ,  UC456  ", []string{"UC123", "UC456"}},
	}
	
	for _, tt := range tests {
		result := ParseChannelIDs(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("ParseChannelIDs(%q) = %v, want %v", tt.input, result, tt.expected)
			continue
		}
		for i := range result {
			if result[i] != tt.expected[i] {
				t.Errorf("ParseChannelIDs(%q)[%d] = %q, want %q", tt.input, i, result[i], tt.expected[i])
			}
		}
	}
}