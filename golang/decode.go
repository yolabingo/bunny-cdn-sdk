package bunnycdn

import (
	"encoding"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
)

const maxMismatches = 20

// decodeLenient decodes data into out. Bunny's specs drift from what the API returns, so a
// value of the wrong type is left at its zero value (nil for a field) and reported, instead of
// failing the call.
func decodeLenient(data []byte, out any) (mismatches []string, err error) {
	hook := json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v any) error {
		target := reflect.TypeOf(v).Elem()
		for target.Kind() == reflect.Pointer {
			target = target.Elem()
		}
		kind := dec.PeekKind()
		if kind == jsontext.KindNull || kind == jsontext.KindInvalid {
			return errors.ErrUnsupported // decode as usual
		}
		// A caller's own type for Do, such as json.RawMessage or time.Time, decides what it accepts.
		switch reflect.New(target).Interface().(type) {
		case json.Unmarshaler, json.UnmarshalerFrom, encoding.TextUnmarshaler, *[]byte:
			return errors.ErrUnsupported
		}
		fits := true
		switch target.Kind() {
		case reflect.Struct, reflect.Map:
			fits = kind == jsontext.KindBeginObject
		case reflect.Slice:
			fits = kind == jsontext.KindBeginArray
		case reflect.String:
			fits = kind == jsontext.KindString
		case reflect.Bool:
			fits = kind == jsontext.KindTrue || kind == jsontext.KindFalse
		case reflect.Float64:
			fits = kind == jsontext.KindNumber
		case reflect.Int64:
			// A number may still not be an integer, so try it.
			raw, err := dec.ReadValue()
			if err != nil {
				return err
			}
			if json.Unmarshal(raw, v) == nil {
				return nil
			}
			reflect.ValueOf(v).Elem().SetZero()
			mismatches = report(mismatches, dec.StackPointer(), target, kind)
			return nil
		}
		if fits {
			return errors.ErrUnsupported
		}
		if err := dec.SkipValue(); err != nil {
			return err
		}
		mismatches = report(mismatches, dec.StackPointer(), target, kind)
		return nil
	})
	err = json.Unmarshal(data, out, json.WithUnmarshalers(hook),
		jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	return mismatches, err
}

func report(list []string, at jsontext.Pointer, want reflect.Type, got jsontext.Kind) []string {
	if len(list) == maxMismatches {
		return append(list, "more not listed")
	}
	if len(list) > maxMismatches {
		return list
	}
	return append(list, fmt.Sprintf("%s: expected %s, got %s", at, want, got))
}
