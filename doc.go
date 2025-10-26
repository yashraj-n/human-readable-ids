// Package hid provides functionality for generating human-readable identifiers
// using combinations of adjectives and nouns from embedded word lists.
//
// The package generates identifiers in the format:
//
//	[prefix-]adjective1[-adjective2...]-noun1[-noun2...][-suffix]
//
// Example identifiers:
//
//	"happy-cat-123"
//	"bright-sunny-morning-456"
//	"my-prefix-clever-fox-789"
//
// For reproducible identifiers, use GenerateWithSeed with a fixed seed value.
// For random identifiers, use Generate with the global math/rand source.
package hid
