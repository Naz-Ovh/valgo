package tests

import (
	"errors"
	"testing"

	"github.com/mrbns/valgo/lib/v"
)

// Fields must be exported, or the JSON decoder cannot fill them.
type customPipeSchema struct {
	Custom  string `json:"custom"`
	Custom2 string `json:"custom2"`
}

func (sc *customPipeSchema) Rules() (v.PipeSet, error) {
	return v.PipeMap{
		"custom": v.CustomPipe(sc.Custom, func(string) error { return nil }),
		"custom2": v.CustomPipe(sc.Custom2, func(val string) error {
			if val == "" {
				return errors.New("cannot be nil")
			}
			if val == "forbidden" {
				return errors.New("is not allowed")
			}
			return nil
		}),
	}, nil
}

func TestCustomPipe(t *testing.T) {
	cases := []struct {
		name, data, wantErr string
	}{
		{"valid", `{"custom":"hello","custom2":"world"}`, ""},
		{"null value", `{"custom":"hello","custom2":null}`, "v.schema_error: custom2: cannot be nil"},
		{"missing value", `{"custom":"hello"}`, "v.schema_error: custom2: cannot be nil"},
		{"rejected value", `{"custom":"hello","custom2":"forbidden"}`, "v.schema_error: custom2: is not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf customPipeSchema
			err := v.ParseBytes([]byte(tc.data), &buf)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.wantErr {
				t.Fatalf("error = %q, want %q", got, tc.wantErr)
			}
		})
	}
}
