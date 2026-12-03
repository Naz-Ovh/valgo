package v

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// TestValidationErrorsJSONV1Fixtures checks validation error wire bytes.
func TestValidationErrorsJSONV1Fixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/json_v1.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	pipe := NewPipeError("<>&é", errors.New("bad "+string([]byte{0xff})))
	values := []any{pipe, &ParseError{}, &ParseError{PreError: errors.New("<pre>"), ParseError: errors.New("bad"), ValidationError: ValidationErrors{pipe}, PostError: errors.New("end")}, ValidationErrors(nil), ValidationErrors{}}
	if len(want) != len(values) {
		t.Fatalf("got %d fixtures, want %d", len(want), len(values))
	}
	for i, value := range values {
		got, err := json.Marshal(value, contract)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want[i] {
			t.Errorf("fixture %d: got %s, want %s", i, got, want[i])
		}
	}
}

type jsonFixtureSchema struct {
	Include
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// TestParserJSONV1Fixtures checks reader and byte parser input behavior.
func TestParserJSONV1Fixtures(t *testing.T) {
	cases := []struct {
		raw                     string
		name                    string
		count                   int
		readerError, bytesError bool
	}{
		{`{"name":"first","name":"last","count":2}`, "last", 2, false, false},
		{`{"NAME":"upper","COUNT":3}`, "upper", 3, false, false},
		{`{"name":"first"} trailing`, "first", 7, false, true},
		{`null`, "initial", 7, false, false},
		{`{}`, "initial", 7, false, false},
		{`{"unknown":1}`, "initial", 7, false, false},
		{`{"count":"2"}`, "initial", 7, true, true},
		{`{"name":3}`, "initial", 7, true, true},
		{"{\"name\":\"" + string([]byte{0xff}) + "\"}", "�", 7, false, false},
	}
	for _, tc := range cases {
		for _, useBytes := range []bool{false, true} {
			value := jsonFixtureSchema{Name: "initial", Count: 7}
			var err error
			if useBytes {
				err = ParseBytes([]byte(tc.raw), &value)
			} else {
				err = Parse(strings.NewReader(tc.raw), &value)
			}
			failed := tc.readerError
			if useBytes {
				failed = tc.bytesError
			}
			if (err != nil) != failed {
				t.Errorf("input %q, bytes %v: error %v, want failure %v", tc.raw, useBytes, err, failed)
			}
			if !failed && (value.Name != tc.name || value.Count != tc.count) {
				t.Errorf("input %q, bytes %v: got %+v", tc.raw, useBytes, value)
			}
		}
	}
}

type jsonFixtureInner struct {
	A int `json:"a"`
	B int `json:"b"`
}

type jsonFixtureMerge struct {
	Map     map[string]int    `json:"map"`
	Slice   []int             `json:"slice"`
	Array   [3]int            `json:"array"`
	Pointer *jsonFixtureInner `json:"pointer"`
	Any     any               `json:"any"`
}

// TestJSONV1MergeFixtures checks v1 decoding into non-empty values.
func TestJSONV1MergeFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/json_merge_v1.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	inputs := []string{
		`{}`, `null`, `{"map":{"b":2}}`, `{"map":{}}`, `{"map":null}`,
		`{"slice":[9]}`, `{"slice":[]}`, `{"slice":null}`,
		`{"array":[9]}`, `{"array":[9,8,7,6]}`, `{"pointer":{"b":9}}`,
		`{"pointer":null}`, `{"any":9007199254740993}`,
		`{"map":{"b":2},"map":{"c":3}}`, `{"MAP":{"b":2}}`,
		`{"array":"wrong"}`, `{"pointer":{"b":"wrong"}}`, `{"any":"9"}`,
		`{"slice":[1]} trailing`,
	}
	if len(want) != len(inputs) {
		t.Fatalf("got %d fixtures, want %d", len(want), len(inputs))
	}
	for i, raw := range inputs {
		value := jsonFixtureMerge{Map: map[string]int{"a": 1}, Slice: []int{1, 2}, Array: [3]int{1, 2, 3}, Pointer: &jsonFixtureInner{A: 1, B: 2}, Any: float64(5)}
		decodeErr := json.Unmarshal([]byte(raw), &value, jsonv1.DefaultOptionsV1())
		encoded, err := json.Marshal(value, jsonv1.DefaultOptionsV1())
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%t %s", decodeErr != nil, encoded)
		if got != want[i] {
			t.Errorf("fixture %d: got %s, want %s", i, got, want[i])
		}
	}
}

type jsonFixtureSpecial struct {
	Bytes    []byte        `json:"bytes"`
	Array    [3]byte       `json:"array"`
	Duration time.Duration `json:"duration"`
	Count    int64         `json:"count,string"`
	Enabled  bool          `json:"enabled,omitempty"`
	Zero     int           `json:"zero,omitempty"`
	Ptr      *int          `json:"ptr"`
}

// TestJSONV1SpecialFixtures checks v1 bytes, duration, string tags, and omission.
func TestJSONV1SpecialFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/json_special_v1.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	values := []jsonFixtureSpecial{{}, {Bytes: []byte{}, Array: [3]byte{0, 127, 255}, Duration: time.Second, Count: 9007199254740993}, {Bytes: []byte{0, 127, 255}, Enabled: true, Zero: 1}}
	if len(want) != len(values) {
		t.Fatalf("got %d fixtures, want %d", len(want), len(values))
	}
	for i, value := range values {
		got, err := json.Marshal(value, jsonv1.DefaultOptionsV1())
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want[i] {
			t.Errorf("fixture %d: got %s, want %s", i, got, want[i])
		}
	}
}

// TestJSONV1SpecialDecodeFixtures checks v1 decoding of special Go types.
func TestJSONV1SpecialDecodeFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/json_special_decode_v1.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	inputs := []string{
		`{}`, `null`, `{"bytes":"AP9/"}`, `{"bytes":[]}`, `{"bytes":null}`,
		`{"array":[9]}`, `{"array":[1,2,3,4]}`, `{"array":"AQID"}`,
		`{"duration":1000000000}`, `{"duration":"1s"}`,
		`{"count":"9007199254740993"}`, `{"count":3}`, `{"count":"bad"}`,
		`{"ptr":null}`, `{"enabled":false}`, `{"unknown":1}`,
		`{"COUNT":"2"}`, `{"count":"2","count":"3"}`, `{"bytes":"AA=="} trailing`,
	}
	if len(want) != len(inputs) {
		t.Fatalf("got %d fixtures, want %d", len(want), len(inputs))
	}
	for i, raw := range inputs {
		p := 8
		value := jsonFixtureSpecial{Bytes: []byte{7}, Array: [3]byte{1, 2, 3}, Duration: 5, Count: 7, Enabled: true, Zero: 1, Ptr: &p}
		decodeErr := json.Unmarshal([]byte(raw), &value, jsonv1.DefaultOptionsV1())
		encoded, err := json.Marshal(value, jsonv1.DefaultOptionsV1())
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%t %s", decodeErr != nil, encoded)
		if got != want[i] {
			t.Errorf("fixture %d: got %s, want %s", i, got, want[i])
		}
	}
}

type jsonFixtureEmbedded struct {
	Field string        `json:"field"`
	N     jsonv1.Number `json:"n"`
}

type jsonFixtureEmbeddedRoot struct {
	*jsonFixtureEmbedded
	Value any `json:"value"`
}

// TestJSONV1EmbeddedFixtures checks v1 embedded pointer and number behavior.
func TestJSONV1EmbeddedFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/json_embedded_v1.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	inputs := []string{
		`{}`, `null`, `{"field":"x","n":9007199254740993}`,
		`{"FIELD":"upper","n":"2"}`, `{"n":null}`, `{"n":"bad"}`,
		`{"value":9007199254740993}`, `{"value":{"key":2}}`,
		`{"field":"a","field":"b"}`, `{"field":3}`, `{"field":"x"} trailing`,
	}
	if len(want) != len(inputs) {
		t.Fatalf("got %d fixtures, want %d", len(want), len(inputs))
	}
	for i, raw := range inputs {
		var value jsonFixtureEmbeddedRoot
		decodeErr := json.Unmarshal([]byte(raw), &value, jsonv1.DefaultOptionsV1())
		encoded, err := json.Marshal(value, jsonv1.DefaultOptionsV1())
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%t %s", decodeErr != nil, encoded)
		if got != want[i] {
			t.Errorf("fixture %d: got %s, want %s", i, got, want[i])
		}
	}
}
