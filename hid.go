package hid

import (
	_ "embed"
	"math/rand"
	"strconv"
	"strings"
)

var SuffixMaxInt = 1 << 10

type Config struct {
	NounsLength      int
	AdjectivesLength int
	Prefix           func() string
	Suffix           func() string
	Seprator         string
}

func DefaultConfig() *Config {
	return &Config{
		NounsLength:      1,
		AdjectivesLength: 1,
		Prefix:           func() string { return "" },
		Suffix:           func() string { return strconv.Itoa(rand.Intn(SuffixMaxInt)) },
		Seprator:         "-",
	}
}

//go:embed words/adjective.txt
var adjectivesFile string

//go:embed words/nouns.txt
var nounsFile string

var (
	Adjectives []string
	Nouns      []string
)

func init() {
	Adjectives = strings.Fields(adjectivesFile)
	Nouns = strings.Fields(nounsFile)
}

// Generate produces a human-readable identifier according to the provided
// config. If config is nil DefaultConfig() will be used.
//
// Note: Generate uses the package-global math/rand source. If you need
// reproducible identifiers you must call GenerateWithSeed.
func Generate(config *Config) string {
	var parts []string
	if strings.TrimSpace(config.Prefix()) != "" {
		parts = append(parts, config.Prefix())
	}
	for range config.AdjectivesLength {
		parts = append(parts, strings.ReplaceAll(Adjectives[rand.Intn(len(Adjectives))], "-", ""))
	}

	for range config.NounsLength {
		parts = append(parts, strings.ReplaceAll(Nouns[rand.Intn(len(Nouns))], "-", ""))
	}

	if strings.TrimSpace(config.Suffix()) != "" {
		parts = append(parts, config.Suffix())
	}
	return strings.Join(parts, config.Seprator)
}

// GenerateWithSeed seeds the global PRNG with the given seed and calls Generate
func GenerateWithSeed(config *Config, seed int64) string {
	rand.Seed(seed)
	return Generate(config)
}
