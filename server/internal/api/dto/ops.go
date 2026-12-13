package dto

import (
	"reflect" //nolint:depguard // Huma's ParamWrapper hands back a reflect.Value

	"github.com/danielgtaylor/huma/v2"
)

type Page struct {
	Cursor string `query:"cursor" doc:"next_cursor of the previous page."`
	Limit  int    `query:"limit" default:"30" minimum:"1" maximum:"100"`
}

type Optional[T any] struct {
	Value T
	IsSet bool
}

func (o *Optional[T]) Receiver() reflect.Value { return reflect.ValueOf(&o.Value).Elem() }

func (o *Optional[T]) OnParamSet(isSet bool, _ any) { o.IsSet = isSet }

func (Optional[T]) Schema(r huma.Registry) *huma.Schema {
	return huma.SchemaFromType(r, reflect.TypeFor[T]())
}
