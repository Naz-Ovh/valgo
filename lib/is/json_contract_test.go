package is

import "testing"

// TestIsJSONV1Fixtures checks the v1 JSON validation acceptance boundary.
func TestIsJSONV1Fixtures(t *testing.T) {
	cases := []struct {
		input string
		valid bool
	}{
		{`null`, true}, {`{}`, true}, {`[]`, true}, {`123`, true},
		{`{"a":1,"a":2}`, true}, {`{"A":1,"a":2}`, true},
		{`"\ud800"`, true}, {"\"" + string([]byte{0xff}) + "\"", true},
		{`{"a":1} trailing`, false}, {`{} {}`, false}, {``, false},
		{`{"a":}`, false}, {`01`, false}, {`NaN`, false},
	}
	for _, tc := range cases {
		if got := IsJSON(tc.input); got != tc.valid {
			t.Errorf("IsJSON(%q) = %v, want %v", tc.input, got, tc.valid)
		}
	}
}
