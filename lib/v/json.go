package v

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
)

// contract makes JSON v2 read and write exactly what the clients were built against:
// names in any case, the last of duplicate names, the known error texts.
var contract = jsonv1.DefaultOptionsV1()

// source remembers why reading stopped, so that a failed read is never taken for bad JSON.
type source struct {
	reader io.Reader
	err    error
}

func (s *source) Read(p []byte) (int, error) {
	n, err := s.reader.Read(p)
	if err != nil && err != io.EOF {
		s.err = err
	}
	return n, err
}

// DecodeJSON reads the first JSON value of reader into to; what follows it is ignored.
// An empty reader is io.EOF, a value that breaks off is io.ErrUnexpectedEOF and a
// failed read is the reader's own error.
func DecodeJSON(reader io.Reader, to any) error {
	input := &source{reader: reader}
	decoder := jsontext.NewDecoder(input, contract)
	value, err := decoder.ReadValue()
	switch {
	case err == nil:
		return json.Unmarshal(value, to, contract)
	case input.err != nil:
		return input.err
	case err == io.EOF:
		return err
	case errors.Is(err, io.ErrUnexpectedEOF):
		return io.ErrUnexpectedEOF
	default:
		// Unmarshal names the same mistake in the words the clients know.
		return json.Unmarshal(decoder.UnreadBuffer(), to, contract)
	}
}
