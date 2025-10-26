package hid

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	id := Generate(DefaultConfig())
	if id == "" {
		t.Error("Generate() returned an empty string")
	}
}

func TestGenerateWithSeed(t *testing.T) {
	config := DefaultConfig()
	id1 := GenerateWithSeed(config, 123)
	id2 := GenerateWithSeed(config, 123)
	if id1 != id2 {
		t.Errorf("GenerateWithSeed() produced different IDs for the same seed: %s != %s", id1, id2)
	}
}

func TestCustomConfig(t *testing.T) {
	config := DefaultConfig()
	config.AdjectivesLength = 2
	config.NounsLength = 3
	id := Generate(config)
	parts := strings.Split(id, config.Seprator)
	// 2 adjectives + 3 nouns + 1 suffix
	if len(parts) != 6 {
		t.Errorf("Generate() with custom config produced wrong number of parts: got %d, want %d", len(parts), 6)
	}
}

func TestPrefixAndSuffix(t *testing.T) {
	config := DefaultConfig()
	config.Prefix = func() string { return "prefix" }
	config.Suffix = func() string { return "suffix" }
	id := Generate(config)
	if !strings.HasPrefix(id, "prefix-") {
		t.Errorf("Generate() with prefix did not start with the prefix: %s", id)
	}
	if !strings.HasSuffix(id, "-suffix") {
		t.Errorf("Generate() with suffix did not end with the suffix: %s", id)
	}
}

func TestSeparator(t *testing.T) {
	config := DefaultConfig()
	config.Seprator = "."
	id := Generate(config)
	if !strings.Contains(id, ".") {
		t.Errorf("Generate() with custom separator did not use the separator: %s", id)
	}
}