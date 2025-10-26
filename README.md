# Human Readable IDs

A Go library for generating human-readable identifiers using combinations of adjectives and nouns. Perfect for creating memorable, friendly identifiers for users, sessions, or any system that benefits from readable names instead of random strings.

## Quick start

A common workflow includes:

**Common Tasks**

- **Generate basic ID:**  
  `id := hid.Generate(hid.DefaultConfig())`

- **Custom configuration:**  
  `config := &hid.Config{NounsLength: 2, AdjectivesLength: 2}`

- **Reproducible IDs:**  
  `id := hid.GenerateWithSeed(config, 7)`

- **Custom format:**  
  `config.Seprator = "_"`


## How Human Readable IDs works

The closest _analogies_ to describe the main features are these:

1. **Readable identifiers**: Generate memorable names like `happy-cat-123` instead of random strings like `a7b9c2d1`
2. **Embedded word lists**: Uses Go's embed directive to include 1,338 adjectives and 2,324 nouns directly in the binary
3. **Configurable generation**: Customize the number of adjectives, nouns, separators, prefixes, and suffixes
4. **Reproducible output**: Generate consistent identifiers using seeded random generation

## Installation

There are several ways to install Human Readable IDs:

### Go Modules (Recommended)

```bash
go get github.com/yashraj-n/human-readable-ids
```

### Go Get

```bash
go get github.com/yashraj-n/human-readable-ids
```

### Manual Installation

```bash
git clone https://github.com/yashraj-n/human-readable-ids.git
cd human-readable-ids
go build
```

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    hid "github.com/yashraj-n/human-readable-ids"
)

func main() {
    // Generate with default configuration
    id := hid.Generate(hid.DefaultConfig())
    fmt.Println(id) // Output: "bright-cat-456"
}
```

### Custom Configuration

```go
config := &hid.Config{
    NounsLength:      2,
    AdjectivesLength: 2,
    Prefix:           func() string { return "user" },
    Suffix:           func() string { return "2024" },
    Seprator:         "_",
}

id := hid.Generate(config)
// Output: "user_happy_clever_cat_dog_2024"
```

### Reproducible IDs

```go
// Always generates the same ID with the same seed
id := hid.GenerateWithSeed(hid.DefaultConfig(), 7)
// Output: "misguided-swallow-447" (always the same with seed 7)
```

## Configuration

The `Config` struct allows you to customize ID generation:

```go
type Config struct {
    NounsLength      int           // Number of nouns to include
    AdjectivesLength int           // Number of adjectives to include
    Prefix           func() string // Custom prefix generator
    Suffix           func() string // Custom suffix generator
    Seprator         string        // Separator between words
}
```

### Example ID Outputs

With default configuration:
- `happy-cat-123`
- `bright-morning-456`
- `clever-fox-789`

With custom configuration (2 adjectives, 2 nouns, underscore separator):
- `bright_happy_cat_dog_2024`
- `clever_wise_morning_sun_2024`

## Contributing

Contributions are welcome! Please see our Contributing Guide for more details.

## License

[MIT LICENSE](./LICENSE)
