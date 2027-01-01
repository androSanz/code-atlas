package projectconfig

import "testing"

func TestTSConfigJSONC(t *testing.T) {
	data := []byte("\xef\xbb\xbf" + `{
		// comment
		"extends": ["./base.json",],
		"references": [{"path": "./app"},],
		"compilerOptions": {
			"baseUrl": "https://example.test/a/*b*/",
			"paths": {"@/*": ["src/*",],},
		}, /* end */
	}`)
	cfg, extends, err := ParseTSConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(extends) != 1 || extends[0] != "./base.json" || cfg.CompilerOptions.BaseURL != "https://example.test/a/*b*/" {
		t.Fatalf("unexpected config: %+v, %v", cfg, extends)
	}
	if len(cfg.References) != 1 || cfg.References[0].Path != "./app" || cfg.CompilerOptions.Paths["@/*"][0] != "src/*" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestInvalidConfigs(t *testing.T) {
	for _, input := range []string{`null`, `{,}`, `{"a": 1 /*`, `{"extends": 4}`, `{"x": "unterminated}`, `{"a": [ , ]}`} {
		if _, _, err := ParseTSConfig([]byte(input)); err == nil {
			t.Errorf("expected error for %q", input)
		}
	}
	for _, input := range []string{`null`, `{"name": "x",}`, `{"dependencies": []}`} {
		if _, err := ParsePackage([]byte(input)); err == nil {
			t.Errorf("expected package error for %q", input)
		}
	}
}

func TestPackageIgnoresScripts(t *testing.T) {
	pkg, err := ParsePackage([]byte(`{"name":"app","scripts":{"postinstall":"exit 1"},"dependencies":{"lib":"^1"}}`))
	if err != nil || pkg.Name != "app" || pkg.Dependencies["lib"] != "^1" {
		t.Fatalf("unexpected package: %+v, %v", pkg, err)
	}
}
