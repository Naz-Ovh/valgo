package v

import (
	jsonv1 "encoding/json"
	"errors"
	"io"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

// decodeTarget has the field kinds the request and document types use.
type decodeTarget struct {
	Name   string             `json:"name"`
	Serial int64              `json:"serial,omitempty"`
	Price  *float64           `json:"price"`
	Tags   []string           `json:"tags"`
	Extra  map[string]any     `json:"extra"`
	Nested struct{ ID uint8 } `json:"nested"`
	Quoted int                `json:"quoted,string"`
	Bytes  []byte             `json:"bytes"`
}

// decodeSeeds are inputs with every mistake a client or a document has made.
var decodeSeeds = []string{
	``, ` `, `{}`, `null`, `[]`, `"x"`, `{`, `{"name"`, `{"name":`, `{"name":"a"`, `{"name":"a",}`, `{"name":"a"} trailing`, `{"name":"a"}{"name":"b"}`,
	`{"NAME":"a","Name":"b","name":"c"}`, `{"name":1}`, `{"name":null,"serial":null}`, `{"serial":"7"}`, `{"serial":1.5}`, `{"serial":1e3}`, `{"serial":9223372036854775808}`,
	`{"price":1e400}`, `{"price":-0.0}`, `{"tags":null}`, `{"tags":"x"}`, `{"tags":[1]}`, `{"tags":["a",null,"b"]}`, `{"extra":{"a":[1,2,{"b":null}]}}`, `{"extra":[]}`,
	`{"nested":{"ID":256}}`, `{"nested":{"id":7}}`, `{"nested":[]}`, `{"quoted":"5"}`, `{"quoted":5}`, `{"quoted":"x"}`, `{"bytes":"aGk="}`, `{"bytes":"aGk"}`, `{"bytes":"a G k ="}`,
	"{\"name\":\"\xff\"}", `{"name":"\ud800"}`, `{"name":"\u00"}`, "{\"name\":\"a\nb\"}", `{name:"a"}`, `{'name':'a'}`, `{"name":"a"` + "\x00" + `}`, `{"unknown":1}`, `tru`, `truex`, `nul`, `01`, `-`, `1.`, `+1`, `[1,2`, `[1 2]`, `{"a" 1}`, `{"a":1 "b":2}`, `//c`, "\ufeff{}",
}

// decodeInputs are the seeds and 20,000 changed copies of them, the same in every run.
func decodeInputs() []string {
	random := rand.New(rand.NewSource(18))
	inputs := append([]string(nil), decodeSeeds...)
	const symbols = `{}[]",:0123456789.eE+-truefalsn \\abu` + "\n\t\x00\xff"
	for range 20_000 {
		text := []byte(decodeSeeds[random.Intn(len(decodeSeeds))])
		for range 1 + random.Intn(3) {
			at := random.Intn(len(text) + 1)
			switch random.Intn(3) {
			case 0:
				text = append(text[:at], append([]byte{symbols[random.Intn(len(symbols))]}, text[at:]...)...)
			case 1:
				text = text[:at]
			default:
				if at < len(text) {
					text[at] = symbols[random.Intn(len(symbols))]
				}
			}
		}
		inputs = append(inputs, string(text))
	}
	return inputs
}

// TestDecodeKeepsTheOldResults compares values and error texts with the old decoder, read at once and byte by byte.
func TestDecodeKeepsTheOldResults(t *testing.T) {
	for _, input := range decodeInputs() {
		for name, reader := range map[string]func() io.Reader{
			"at once":      func() io.Reader { return strings.NewReader(input) },
			"byte by byte": func() io.Reader { return iotest.OneByteReader(strings.NewReader(input)) },
		} {
			old, now := decodeTarget{Name: "before"}, decodeTarget{Name: "before"}
			oldErr, nowErr := jsonv1.NewDecoder(reader()).Decode(&old), DecodeJSON(reader(), &now)
			if !reflect.DeepEqual(old, now) || (oldErr == nil) != (nowErr == nil) || (oldErr != nil && oldErr.Error() != nowErr.Error()) {
				t.Fatalf("%s %q:\nold %+v, %v\nnow %+v, %v", name, input, old, oldErr, now, nowErr)
			}
		}
	}
}

// TestDecodeReportsAFailedRead checks that a broken connection is not called bad JSON.
func TestDecodeReportsAFailedRead(t *testing.T) {
	failure := errors.New("connection reset")
	for _, start := range []string{``, `{`, `{"name":"a`} {
		reader := io.MultiReader(strings.NewReader(start), iotest.ErrReader(failure))
		if err := DecodeJSON(reader, new(decodeTarget)); !errors.Is(err, failure) {
			t.Errorf("after %q: %v", start, err)
		}
	}
}
