package scanner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// LoadOptions reads an explicitly selected local CodeAtlas configuration.
func LoadOptions(filename string) (Options, error) {
	f, err := os.Open(filename)
	if err != nil {
		return Options{}, err
	}
	defer f.Close()
	const maxConfigBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if err != nil {
		return Options{}, err
	}
	if len(data) > maxConfigBytes {
		return Options{}, fmt.Errorf("configuration exceeds %d bytes", maxConfigBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var options *Options
	if err := decoder.Decode(&options); err != nil {
		return Options{}, fmt.Errorf("invalid configuration: %w", err)
	}
	if options == nil {
		return Options{}, fmt.Errorf("configuration must be an object")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Options{}, fmt.Errorf("configuration contains trailing data")
	}
	if _, err := options.normalized(); err != nil {
		return Options{}, err
	}
	return *options, nil
}
