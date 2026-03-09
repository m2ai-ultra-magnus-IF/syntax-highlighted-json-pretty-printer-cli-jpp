package main

// Config holds all configuration options for jpp
type Config struct {
	IndentSize int
	NoColor    bool
	Compact    bool
	SortKeys   bool
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		IndentSize: 2,
		NoColor:    false,
		Compact:    false,
		SortKeys:   false,
	}
}
