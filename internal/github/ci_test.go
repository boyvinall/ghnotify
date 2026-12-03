package github

import "testing"

func TestCIStatusFromRollupState(t *testing.T) {
	cases := map[string]CIStatus{
		"SUCCESS":  CIPassing,
		"FAILURE":  CIFailing,
		"ERROR":    CIFailing,
		"PENDING":  CIPending,
		"EXPECTED": CIPending,
		"":         CIUnknown,
		"OTHER":    CIUnknown,
	}
	for state, want := range cases {
		if got := ciStatusFromRollupState(state); got != want {
			t.Errorf("%q: got %v, want %v", state, got, want)
		}
	}
}
