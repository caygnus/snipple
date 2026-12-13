package dto

import (
	"reflect" //nolint:depguard // Huma's ParamWrapper hands back a reflect.Value

	"github.com/danielgtaylor/huma/v2"
)

// Page is the keyset pagination every list takes.
type Page struct {
	Cursor string `query:"cursor" doc:"next_cursor of the previous page."`
	Limit  int    `query:"limit" default:"30" minimum:"1" maximum:"100"`
}

// Optional is a query param that records whether the request sent it; Huma rejects pointer params.
type Optional[T any] struct {
	Value T
	IsSet bool
}

// Receiver is where Huma parses the value.
func (o *Optional[T]) Receiver() reflect.Value { return reflect.ValueOf(&o.Value).Elem() }

// OnParamSet records that the param was sent.
func (o *Optional[T]) OnParamSet(isSet bool, _ any) { o.IsSet = isSet }

// Schema is the schema of the wrapped value, so a client sees a plain boolean.
func (Optional[T]) Schema(r huma.Registry) *huma.Schema {
	return huma.SchemaFromType(r, reflect.TypeFor[T]())
}
