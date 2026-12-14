package main

import "testing"

func TestRequiresCLIRevision(t *testing.T) {
	for _, tc := range []struct {
		commit string
		want   bool
	}{
		{"unborn", false},
		{"unborn-dirty", false},
		{"unborn-dirty-dirty", true},
		{"", true},
		{"48cd806da84811bc24ee7c5fae1c7370ea2e985d", true},
		{"48cd806da84811bc24ee7c5fae1c7370ea2e985d-dirty", true},
	} {
		if got := requiresCLIRevision(tc.commit, "false"); got != tc.want {
			t.Errorf("development commit %q requires revision = %t, want %t", tc.commit, got, tc.want)
		}
		if !requiresCLIRevision(tc.commit, "true") {
			t.Errorf("release commit %q allowed a missing revision", tc.commit)
		}
	}
}
