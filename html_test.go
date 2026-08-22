package gohtml_test

import (
	"testing"

	"github.com/dubr0vin/gohtml"
	a "github.com/dubr0vin/gohtml/attributes"
)

var (
	_ gohtml.DivAttributes    = a.Class("card")
	_ gohtml.DivAttributes    = a.Data("state", "ready")
	_ gohtml.DivAttributes    = gohtml.Attr("aria-label", "Card")
	_ gohtml.ImgAttributes    = a.Src("photo.jpg")
	_ gohtml.InputAttributes  = a.Disabled()
	_ gohtml.ObjectAttributes = a.ObjectData("movie.mp4")
)

func TestHTML(t *testing.T) {
	h := gohtml.New()
	h.Doctype()
	for h.HTML(a.Lang("en")) {
		for h.Body() {
			for h.Div(a.Class(`a&b`), a.Data("state", "ready"), a.Aria("label", "Greeting"), a.Hidden("")) {
				h.Text("<hello>")
				h.Br()
				h.Img(a.Src(`x"y`))
			}
			h.Input(a.Disabled())
		}
	}
	want := `<!doctype html><html lang="en"><body><div class="a&amp;b" data-state="ready" aria-label="Greeting" hidden="">&lt;hello&gt;<br><img src="x&#34;y"></div><input disabled></body></html>`
	if got := h.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestDataAndAriaAcceptPrefixedNames(t *testing.T) {
	h := gohtml.New()
	for h.Div(a.Data("data-state", "ready"), a.Aria("aria-live", "polite")) {
	}
	if got, want := h.String(), `<div data-state="ready" aria-live="polite"></div>`; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestCustomElements(t *testing.T) {
	h := gohtml.New()
	for h.Block("my-widget", a.ID("x")) {
		h.Leaf("slot")
	}
	if got, want := h.String(), `<my-widget id="x"><slot></slot></my-widget>`; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
