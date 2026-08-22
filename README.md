# gohtml

`gohtml` is a type-safe HTML builder for Go. It provides a method for every
standard HTML element and catches attributes used on the wrong element at
compile time.

```go
h.Img(a.Src("portrait.jpg"), a.Alt("Portrait")) // compiles
h.Div(a.Src("portrait.jpg"))                    // does not compile
```

The API produces HTML directly and does not require templates, reflection, or a
browser DOM.

## Installation

```sh
go get github.com/dubr0vin/gohtml
```

Go 1.18 or newer is required.

## Quick start

```go
package main

import (
	"fmt"

	"github.com/dubr0vin/gohtml"
	a "github.com/dubr0vin/gohtml/attributes"
)

func main() {
	h := gohtml.New()
	h.Doctype()

	for h.HTML(a.Lang("en")) {
		for h.Head() {
			for h.Title() {
				h.Text("Hello")
			}
		}
		for h.Body() {
			for h.Main(a.Class("page"), a.ID("content")) {
				for h.H1() {
					h.Text("Hello, world!")
				}
				h.Img(a.Src("portrait.jpg"), a.Alt("Portrait"))
			}
		}
	}

	fmt.Print(h.String())
}
```

Output:

```html
<!doctype html><html lang="en"><head><title>Hello</title></head><body><main class="page" id="content"><h1>Hello, world!</h1><img src="portrait.jpg" alt="Portrait"></main></body></html>
```

## Elements

Elements that can contain children are used as `for` conditions:

```go
for h.Article(a.Class("post")) {
	for h.H2() {
		h.Text("Article title")
	}
	for h.P() {
		h.Text("Article body")
	}
}
```

Void elements such as `Img`, `Input`, `Meta`, and `Br` are regular method calls:

```go
h.Img(a.Src("photo.jpg"), a.Alt("A mountain"))
h.Input(a.Type("email"), a.Name("email"), a.Required())
h.Br()
```

### Important loop restriction

Do not use `break` or `return` inside an element loop. The second evaluation of
the loop condition restores the parent element, and skipping it leaves the
builder at the wrong nesting level.

```go
for h.Div() {
	h.Text("content")
	// Do not break or return here.
}
```

`continue` is safe. Returning after the loop has finished is also safe.

## Attributes

Standard attributes are in the `attributes` package, conventionally imported
as `a`:

```go
import a "github.com/dubr0vin/gohtml/attributes"

for h.A(a.Href("/docs"), a.Class("button")) {
	h.Text("Documentation")
}
h.Input(a.Disabled(), a.Name("query"))
```

Each element accepts only attributes allowed by the HTML Living Standard. Invalid
combinations are compile-time errors:

```go
h.Img(a.Src("photo.jpg"), a.Alt("Photo")) // valid
h.Input(a.Disabled())                      // valid
h.Div(a.Disabled())                        // compile error
h.Div(a.Src("photo.jpg"))                 // compile error
```

Use `a.Data` and `a.Aria` for extensible `data-*` and `aria-*` attributes.
They are accepted by every element:

```go
for h.Div(
	a.Data("controller", "menu"),
	a.Aria("label", "Main menu"),
) {
	// ...
}
```

Prefixes are optional, so `a.Data("state", "ready")` and
`a.Data("data-state", "ready")` produce the same attribute. Use `a.Attr` for
other non-standard attributes:

```go
h.Div(a.Attr("vendor-feature", "enabled"))
```

Custom boolean attributes can be created with `a.Bool`:

```go
h.Input(a.Bool("data-ready"))
```

## Text and raw HTML

`Text` escapes HTML-sensitive characters:

```go
h.Text("<strong>Hello</strong>")
// &lt;strong&gt;Hello&lt;/strong&gt;
```

`Raw` writes content without escaping. Only use it with trusted HTML:

```go
h.Raw("<strong>Hello</strong>")
```

## Custom elements

Use `Block` for a custom element with children and `Leaf` for one without
children:

```go
for h.Block("user-card", a.Data("user-id", "42")) {
	h.Text("Bob")
}

h.Leaf("loading-spinner")
```

## HTML standard coverage

The typed API is generated from a checked-in snapshot of the
[WHATWG HTML Living Standard](https://html.spec.whatwg.org/multipage/indices.html).
The snapshot includes standard elements, their allowed attributes, boolean
attribute semantics, and event-handler attributes.

For maintainers, refresh and verify the snapshot with:

```sh
go run ./internal/cmd/updatespec
go generate ./...
go test ./...
go vet ./...
```

The repository also includes a monthly workflow that opens a pull request when
the standard changes.

## License

MIT
