package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestRunRejectsUnexpectedArgumentsBeforeConfig(t *testing.T) {
	t.Setenv("CONTRACT_READINESS_ENABLED", "not-a-boolean")

	err := run([]string{"--unexpected"}, io.Discard)
	if err == nil {
		t.Fatal("expected error for unexpected argument, got nil")
	}
	if !strings.Contains(err.Error(), "takes no arguments") {
		t.Fatalf("expected argument error before config check, got %q", err.Error())
	}
}

func TestRunWithoutArgumentsChecksConfig(t *testing.T) {
	t.Setenv("CONTRACT_READINESS_ENABLED", "not-a-boolean")

	err := run(nil, io.Discard)
	if err == nil {
		t.Fatal("expected config error for invalid CONTRACT_READINESS_ENABLED, got nil")
	}
	if !strings.Contains(err.Error(), "CONTRACT_READINESS_ENABLED") {
		t.Fatalf("expected CONTRACT_READINESS_ENABLED error, got %q", err.Error())
	}
}

func TestRunHelpNamesSettingsWithoutValues(t *testing.T) {
	t.Setenv("CONTRACT_PROBE_URL", "https://private.example.test/contract.json")
	t.Setenv("CONTRACT_READINESS_ENABLED", "not-a-boolean")

	for _, arg := range []string{"--help", "-help", "-h"} {
		var out bytes.Buffer
		if err := run([]string{arg}, &out); err != nil {
			t.Fatalf("run(%q) returned error: %v", arg, err)
		}
		for _, want := range []string{"usage: contract-probe", "CONTRACT_PROBE_URL", "CONTRACT_READINESS_ENABLED"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("run(%q) help does not contain %q:\n%s", arg, want, out.String())
			}
		}
		if strings.Contains(out.String(), "private.example.test") {
			t.Errorf("run(%q) help printed the CONTRACT_PROBE_URL value:\n%s", arg, out.String())
		}
	}
}

func TestRunHelpWithExtraArgumentStillFails(t *testing.T) {
	err := run([]string{"--help", "extra"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "takes no arguments") {
		t.Fatalf("expected argument error for --help with an extra argument, got %v", err)
	}
}
