//go:build arm

package json

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"io"
)

type stdAPI struct{}

var API stdAPI

func Marshal(v interface{}) ([]byte, error) {
	return API.Marshal(v)
}

func Unmarshal(data []byte, v interface{}) error {
	return API.Unmarshal(data, v)
}

func MarshalString(v interface{}) (string, error) {
	data, err := API.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func UnmarshalString(value string, v interface{}) error {
	return API.Unmarshal([]byte(value), v)
}

func MarshalIndent(v interface{}, prefix, indent string) ([]byte, error) {
	return API.MarshalIndent(v, prefix, indent)
}

func (stdAPI) Marshal(v interface{}) ([]byte, error) {
	return stdjson.Marshal(v)
}

func (stdAPI) Unmarshal(data []byte, v interface{}) error {
	decoder := stdjson.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(v); err != nil {
		return err
	}

	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func (stdAPI) MarshalIndent(v interface{}, prefix, indent string) ([]byte, error) {
	return stdjson.MarshalIndent(v, prefix, indent)
}

func (stdAPI) NewDecoder(r io.Reader) Decoder {
	decoder := stdjson.NewDecoder(r)
	decoder.UseNumber()
	return decoder
}

func (stdAPI) NewEncoder(w io.Writer) Encoder {
	encoder := stdjson.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	return encoder
}
