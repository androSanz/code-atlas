package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{nil, 0},
		{[]string{"help"}, 0},
		{[]string{"version"}, 0},
		{[]string{"doctor"}, 0},
		{[]string{"unknown"}, 2},
		{[]string{"version", "extra"}, 2},
	} {
		var stdout, stderr bytes.Buffer
		if got := run(tc.args, &stdout, &stderr); got != tc.code {
			t.Errorf("run(%v) = %d, want %d", tc.args, got, tc.code)
		}
		if tc.code == 0 && stdout.Len() == 0 {
			t.Errorf("run(%v) produced no output", tc.args)
		}
		if tc.code != 0 && stderr.Len() == 0 {
			t.Errorf("run(%v) produced no error", tc.args)
		}
	}
}
