// Package gohtml provides a small, typed HTML-building DSL.
package gohtml

import (
	"html"
	"strings"

	"github.com/dubr0vin/godsl"
)

// AttributeValue is the serialized representation of an HTML attribute.
type AttributeValue struct {
	Name    string
	Value   string
	Boolean bool
}

// Attribute is implemented by typed attributes and custom attributes.
type Attribute interface {
	HTMLAttribute() AttributeValue
}

type customAttribute struct{ value AttributeValue }

func (a customAttribute) HTMLAttribute() AttributeValue { return a.value }

// Attr creates an attribute with a value.
func Attr(name, value string) customAttribute {
	return customAttribute{value: AttributeValue{Name: name, Value: value}}
}

// BoolAttr creates a boolean attribute such as disabled or required.
func BoolAttr(name string) customAttribute {
	return customAttribute{value: AttributeValue{Name: name, Boolean: true}}
}

type nodeKind uint8

const (
	rootNode nodeKind = iota
	elementNode
	textNode
	rawNode
	doctypeNode
)

// Element is a node in the generated HTML tree.
type Element struct {
	kind       nodeKind
	tag        string
	text       string
	attributes []Attribute
	children   []*Element
}

// AddChild implements godsl.Node.
func (e *Element) AddChild(child *Element) { e.children = append(e.children, child) }

// HTML builds an HTML document. It is stateful and is not safe for concurrent use.
type HTML struct {
	dsl *godsl.DSL[*Element]
}

// New creates an empty HTML builder.
func New() *HTML {
	return &HTML{dsl: godsl.NewDSL(&Element{kind: rootNode})}
}

// NewHTML is an explicit alias for New.
func NewHTML() *HTML { return New() }

// Element creates an element node. The attribute slice is copied.
func (h *HTML) Element(tag string, attributes []Attribute) *Element {
	attrs := append([]Attribute(nil), attributes...)
	return &Element{kind: elementNode, tag: tag, attributes: attrs}
}

func collectAttributes[T Attribute](values []T) []Attribute {
	attributes := make([]Attribute, len(values))
	for index, value := range values {
		attributes[index] = value
	}
	return attributes
}

// Block adds a custom container element and enters it for one DSL loop iteration.
func (h *HTML) Block(tag string, attributes ...Attribute) bool {
	return h.dsl.Block(h.Element(tag, attributes))
}

// Leaf adds a custom element without entering it.
func (h *HTML) Leaf(tag string, attributes ...Attribute) {
	h.dsl.Leaf(h.Element(tag, attributes))
}

// Text appends escaped text.
func (h *HTML) Text(value string) {
	h.dsl.Leaf(&Element{kind: textNode, text: value})
}

// Raw appends unescaped HTML. Only pass trusted content.
func (h *HTML) Raw(value string) {
	h.dsl.Leaf(&Element{kind: rawNode, text: value})
}

// Doctype appends <!doctype html>.
func (h *HTML) Doctype() { h.dsl.Leaf(&Element{kind: doctypeNode}) }

// String renders the document.
func (h *HTML) String() string {
	var b strings.Builder
	render(&b, h.dsl.Root())
	return b.String()
}

func render(b *strings.Builder, n *Element) {
	switch n.kind {
	case rootNode:
		for _, child := range n.children {
			render(b, child)
		}
	case textNode:
		b.WriteString(html.EscapeString(n.text))
	case rawNode:
		b.WriteString(n.text)
	case doctypeNode:
		b.WriteString("<!doctype html>")
	case elementNode:
		b.WriteByte('<')
		b.WriteString(n.tag)
		for _, attr := range n.attributes {
			value := attr.HTMLAttribute()
			b.WriteByte(' ')
			b.WriteString(value.Name)
			if !value.Boolean {
				b.WriteString(`="`)
				b.WriteString(html.EscapeString(value.Value))
				b.WriteByte('"')
			}
		}
		b.WriteByte('>')
		for _, child := range n.children {
			render(b, child)
		}
		if !voidElements[n.tag] {
			b.WriteString("</")
			b.WriteString(n.tag)
			b.WriteByte('>')
		}
	}
}
