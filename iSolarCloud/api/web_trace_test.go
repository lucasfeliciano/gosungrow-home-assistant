package api

import "testing"

func TestHTTPTraceBooleanEnablement(t *testing.T) {
	for _, raw := range []string{"", "0", "false", "off", "no", "invalid", " false "} {
		if httpTraceEnabled(raw) {
			t.Fatalf("trace enabled for %q", raw)
		}
	}
	for _, raw := range []string{"1", "true", "yes", "on", " TRUE ", "On"} {
		if !httpTraceEnabled(raw) {
			t.Fatalf("trace disabled for %q", raw)
		}
	}
}
