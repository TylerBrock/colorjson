package colorjson_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/TylerBrock/colorjson"
)

func TestMarshalUnsupportedType(t *testing.T) {
	raw := json.RawMessage(`{"name":"example"}`)
	for _, value := range []interface{}{
		raw,
		map[string]interface{}{"nested": []interface{}{true, raw}},
	} {
		got, err := colorjson.Marshal(value)
		if e, ok := err.(*json.UnsupportedTypeError); !ok || e.Type != reflect.TypeOf(raw) {
			t.Errorf("Marshal(%T) error = %v, want unsupported json.RawMessage", value, err)
		}
		if got != nil {
			t.Errorf("Marshal(%T) returned partial output %q", value, got)
		}
	}
}

func TestMarshalSupportedValues(t *testing.T) {
	f := colorjson.NewFormatter()
	f.DisabledColor = true
	got, err := f.Marshal([]interface{}{true, nil, "text", json.Number("42")})
	if err != nil || string(got) != `[ true, null, "text", 42 ]` {
		t.Errorf("Marshal returned %q, %v", got, err)
	}
}
