// Package attributes provides typed constructors for HTML attributes.
// It is commonly imported with the short name a:
//
//	import a "github.com/dubr0vin/gohtml/attributes"
package attributes

import (
	"strings"

	"github.com/dubr0vin/gohtml"
)

// CustomAttribute is accepted by every HTML element. It is used for extensible
// data-*, aria-*, and non-standard attributes.
type CustomAttribute struct{ Value gohtml.AttributeValue }

func (a CustomAttribute) HTMLAttribute() gohtml.AttributeValue { return a.Value }

// Attr creates a custom attribute with a value. Use it for data-*, aria-*,
// and non-standard attributes.
func Attr(name, value string) CustomAttribute {
	return CustomAttribute{Value: gohtml.AttributeValue{Name: name, Value: value}}
}

// Bool creates a custom boolean attribute.
func Bool(name string) CustomAttribute {
	return CustomAttribute{Value: gohtml.AttributeValue{Name: name, Boolean: true}}
}

// Data creates a custom data-* attribute. Name may include the data- prefix.
func Data(name, value string) CustomAttribute {
	return Attr("data-"+strings.TrimPrefix(name, "data-"), value)
}

// Aria creates an ARIA attribute. Name may include the aria- prefix.
func Aria(name, value string) CustomAttribute {
	return Attr("aria-"+strings.TrimPrefix(name, "aria-"), value)
}
