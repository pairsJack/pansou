//go:build arm

package json

import (
	stdjson "encoding/json"
	"io"
)

type Decoder = *stdjson.Decoder
type Encoder = *stdjson.Encoder
type RawMessage = stdjson.RawMessage
type Number = stdjson.Number

func NewDecoder(r io.Reader) Decoder {
	return API.NewDecoder(r)
}

func NewEncoder(w io.Writer) Encoder {
	return API.NewEncoder(w)
}
