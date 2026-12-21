//go:build go1.27

package omit

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// MarshalJSONTo marshals the value.
// It implements [json.MarshalerTo] and is preferred over [Omit.MarshalJSON] by encoding/json/v2.
// Unlike [Omit.MarshalJSON], the value is marshaled with the options of enc.
func (o Omit[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, o.Value)
}

// UnmarshalJSONFrom unmarshals the value and marks it as present.
// It implements [json.UnmarshalerFrom] and is preferred over [Omit.UnmarshalJSON] by encoding/json/v2.
// Unlike [Omit.UnmarshalJSON], the value is unmarshaled with the options of dec.
func (o *Omit[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v T
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	o.Value = v
	o.OK = true
	return nil
}
