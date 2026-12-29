package arona

import (
	"encoding/json"
	"io"
)

// JSONSerializer defines methods for serializing and deserializing JSON data.
type JSONSerializer interface {
	Serialize(v any, indent string) ([]byte, error)
	Deserialize(data []byte, v any) error
	DeserializeReader(r io.Reader, v any) error
}

// DefaultJSONSerializer is the default implementation of JSONSerializer using the encoding/json package.
type DefaultJSONSerializer struct{}

// Serialize serializes a value into JSON.
func (*DefaultJSONSerializer) Serialize(v any, indent string) ([]byte, error) {
	if indent != "" {
		return json.MarshalIndent(v, "", indent) //nolint:wrapcheck // no need to wrap
	}
	return json.Marshal(v) //nolint:wrapcheck // no need to wrap
}

// Deserialize deserializes JSON data into a value.
func (*DefaultJSONSerializer) Deserialize(data []byte, v any) error {
	return json.Unmarshal(data, v) //nolint:wrapcheck // no need to wrap
}

// DeserializeReader deserializes JSON data from a reader into a value.
func (*DefaultJSONSerializer) DeserializeReader(r io.Reader, v any) error {
	return json.NewDecoder(r).Decode(v) //nolint:wrapcheck // no need to wrap
}
