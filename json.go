package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// jsonObject is a JSON object, which preserves the order of its keys.
// Other JSON values are represented by []any, string, json.Number, bool
// and nil.
type jsonObject struct {
	keys   []string
	values map[string]any
}

func newJSONObject() *jsonObject {
	return &jsonObject{values: map[string]any{}}
}

func (o *jsonObject) get(key string) (any, bool) {
	val, ok := o.values[key]
	return val, ok
}

// set updates the value of an existing key in place or appends a new key.
func (o *jsonObject) set(key string, val any) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = val
}

// getString returns the string value of key. If the key doesn't exist,
// false is returned as the second value. If the value isn't a string,
// an error is returned.
func (o *jsonObject) getString(key string) (string, bool, error) {
	val, ok := o.values[key]
	if !ok {
		return "", false, nil
	}
	s, ok := val.(string)
	if !ok {
		return "", false, fmt.Errorf("the value of %q is not a string", key)
	}
	return s, true, nil
}

func parseJSON(text string) (*jsonObject, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	val, err := decodeJSONValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected content after the JSON value")
	}
	obj, ok := val.(*jsonObject)
	if !ok {
		return nil, errors.New("the JSON value is not an object")
	}
	return obj, nil
}

func decodeJSONValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		obj := newJSONObject()
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			val, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			obj.set(keyTok.(string), val)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return obj, nil
	case json.Delim('['):
		arr := []any{}
		for dec.More() {
			val, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return arr, nil
	default:
		return tok, nil
	}
}

// stringifyJSON formats the value with line breaks and two-space
// indentation, without a trailing line break.
func stringifyJSON(val any) (string, error) {
	var b bytes.Buffer
	if err := writeJSONValue(&b, val, 1); err != nil {
		return "", err
	}
	return b.String(), nil
}

func writeJSONValue(b *bytes.Buffer, val any, level int) error {
	switch v := val.(type) {
	case *jsonObject:
		b.WriteByte('{')
		for i, key := range v.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONIndent(b, level)
			if err := writeJSONScalar(b, key); err != nil {
				return err
			}
			b.WriteString(": ")
			if err := writeJSONValue(b, v.values[key], level+1); err != nil {
				return err
			}
		}
		if len(v.keys) > 0 {
			writeJSONIndent(b, level-1)
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONIndent(b, level)
			if err := writeJSONValue(b, item, level+1); err != nil {
				return err
			}
		}
		if len(v) > 0 {
			writeJSONIndent(b, level-1)
		}
		b.WriteByte(']')
	default:
		return writeJSONScalar(b, v)
	}
	return nil
}

func writeJSONScalar(b *bytes.Buffer, val any) error {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(val); err != nil {
		return err
	}
	// Encode appends a line break.
	b.Truncate(b.Len() - 1)
	return nil
}

func writeJSONIndent(b *bytes.Buffer, level int) {
	b.WriteByte('\n')
	for range level {
		b.WriteString("  ")
	}
}
