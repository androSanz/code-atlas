// Package projectconfig reads declarative JSON and JSONC project metadata.
package projectconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type TSConfig struct {
	Extends    json.RawMessage `json:"extends"`
	References []struct {
		Path string `json:"path"`
	} `json:"references"`
	CompilerOptions struct {
		BaseURL string              `json:"baseUrl"`
		Paths   map[string][]string `json:"paths"`
	} `json:"compilerOptions"`
}

type Package struct {
	Name                 string            `json:"name"`
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

// ParseTSConfig accepts JSON with comments and trailing commas. It does not
// resolve extends, substitute environment variables or execute configuration.
func ParseTSConfig(data []byte) (TSConfig, []string, error) {
	var cfg TSConfig
	clean, err := cleanJSONC(data)
	if err != nil {
		return cfg, nil, err
	}
	if trimmed := bytes.TrimSpace(clean); len(trimmed) == 0 || trimmed[0] != '{' {
		return cfg, nil, fmt.Errorf("tsconfig must be an object")
	}
	if err := json.Unmarshal(clean, &cfg); err != nil {
		return cfg, nil, err
	}
	var extends []string
	if len(cfg.Extends) != 0 && !bytes.Equal(cfg.Extends, []byte("null")) {
		var single string
		if err := json.Unmarshal(cfg.Extends, &single); err == nil {
			extends = []string{single}
		} else if err := json.Unmarshal(cfg.Extends, &extends); err != nil {
			return cfg, nil, fmt.Errorf("invalid extends: %w", err)
		}
	}
	return cfg, extends, nil
}

// ParsePackage reads package.json as strict JSON and ignores scripts.
func ParsePackage(data []byte) (Package, error) {
	var pkg Package
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if trimmed := bytes.TrimSpace(data); len(trimmed) == 0 || trimmed[0] != '{' {
		return pkg, fmt.Errorf("package must be an object")
	}
	err := json.Unmarshal(data, &pkg)
	return pkg, err
}

// cleanJSONC preserves offsets and line breaks while removing comments and
// trailing commas outside quoted strings.
func cleanJSONC(data []byte) ([]byte, error) {
	out := append([]byte(nil), data...)
	if bytes.HasPrefix(out, []byte{0xef, 0xbb, 0xbf}) {
		out[0], out[1], out[2] = ' ', ' ', ' '
	}
	inString, escaped := false, false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c != '/' || i+1 >= len(out) {
			continue
		}
		switch out[i+1] {
		case '/':
			out[i], out[i+1] = ' ', ' '
			i += 2
			for i < len(out) && out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
				i++
			}
			i--
		case '*':
			out[i], out[i+1] = ' ', ' '
			i += 2
			closed := false
			for i < len(out) {
				if out[i] == '*' && i+1 < len(out) && out[i+1] == '/' {
					out[i], out[i+1] = ' ', ' '
					i++
					closed = true
					break
				}
				if out[i] != '\n' && out[i] != '\r' {
					out[i] = ' '
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated block comment")
			}
		}
	}
	inString, escaped = false, false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
		} else if c == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\n' || out[j] == '\r' || out[j] == '\t') {
				j++
			}
			k := i - 1
			for k >= 0 && (out[k] == ' ' || out[k] == '\n' || out[k] == '\r' || out[k] == '\t') {
				k--
			}
			if k >= 0 && out[k] != '{' && out[k] != '[' && out[k] != ':' && out[k] != ',' && j < len(out) && (out[j] == '}' || out[j] == ']') {
				out[i] = ' '
			}
		}
	}
	return out, nil
}
