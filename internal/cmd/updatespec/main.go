// Command updatespec refreshes the checked-in HTML API manifest from WHATWG.
package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dubr0vin/gohtml/internal/spec"
)

const sourceURL = "https://html.spec.whatwg.org/multipage/indices.html"

var (
	rowRE              = regexp.MustCompile(`(?s)<tr><th>(.*?)<td`)
	rowStartRE         = regexp.MustCompile(`<tr><th[^>]*>`)
	elementRE          = regexp.MustCompile(`<code[^>]*><a[^>]*>([a-z][a-z0-9-]*)</a></code>`)
	attributeRE        = regexp.MustCompile(`<code>([a-z][a-z0-9-]*)</code>`)
	attributeElementRE = regexp.MustCompile(`<code[^>]*><a[^>]*>([a-z][a-z0-9-]*)</a></code>`)
	updatedRE          = regexp.MustCompile(`Last Updated <span[^>]*>([^<]+)</span>`)
)

var voidElements = []string{"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"}

func main() {
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Get(sourceURL)
	if err != nil {
		fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		fatal(fmt.Errorf("GET %s: %s", sourceURL, response.Status))
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fatal(err)
	}

	document := string(body)
	elementsSection := section(document, `<h3 id=elements-3`, `<h3 id=element-content-categories`)
	attributesSection := section(document, `<h3 id=attributes-3`, `<h3 id=element-interfaces`)

	elementSet := make(map[string]bool)
	for _, row := range rowRE.FindAllStringSubmatch(elementsSection, -1) {
		for _, match := range elementRE.FindAllStringSubmatch(row[1], -1) {
			elementSet[match[1]] = true
		}
	}
	elements := keys(elementSet)

	attributesByName := make(map[string]*spec.Attribute)
	seenAttributes := make(map[string]bool)
	rowStarts := rowStartRE.FindAllStringIndex(attributesSection, -1)
	for index, bounds := range rowStarts {
		end := len(attributesSection)
		if index+1 < len(rowStarts) {
			end = rowStarts[index+1][0]
		}
		row := attributesSection[bounds[0]:end]
		match := attributeRE.FindStringSubmatch(row)
		if match == nil {
			continue
		}
		seenAttributes[match[1]] = true
		allowedCell := firstCell(row)
		allowedSet := make(map[string]bool)
		for _, elementMatch := range attributeElementRE.FindAllStringSubmatch(allowedCell, -1) {
			if elementSet[elementMatch[1]] {
				allowedSet[elementMatch[1]] = true
			}
		}
		attribute := attributesByName[match[1]]
		if attribute == nil {
			attribute = &spec.Attribute{Name: match[1]}
			attributesByName[match[1]] = attribute
		}
		attribute.Boolean = attribute.Boolean || strings.Contains(row, "common-microsyntaxes.html#boolean-attribute")
		attribute.Global = attribute.Global || strings.Contains(allowedCell, ">HTML elements</a>")
		for _, element := range attribute.Elements {
			allowedSet[element] = true
		}
		attribute.Elements = keys(allowedSet)
	}
	attributes := make([]spec.Attribute, 0, len(attributesByName))
	for _, attribute := range attributesByName {
		attributes = append(attributes, *attribute)
	}
	sort.Slice(attributes, func(i, j int) bool { return attributes[i].Name < attributes[j].Name })

	validate(elements, elementSet, attributes, seenAttributes)
	lastUpdated := "unknown"
	if match := updatedRE.FindStringSubmatch(document); match != nil {
		lastUpdated = strings.TrimSpace(html.UnescapeString(match[1]))
	}
	manifest := spec.Manifest{Source: sourceURL, LastUpdated: lastUpdated, Elements: elements, Void: voidElements, Attributes: attributes}
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		fatal(err)
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile("internal/spec/spec.json", encoded, 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("updated internal/spec/spec.json: %d elements, %d attributes (WHATWG %s)\n", len(elements), len(attributes), lastUpdated)
}

func section(document, startMarker, endMarker string) string {
	start := strings.Index(document, startMarker)
	if start < 0 {
		fatal(fmt.Errorf("start marker %q not found; WHATWG markup may have changed", startMarker))
	}
	endRelative := strings.Index(document[start:], endMarker)
	if endRelative < 0 {
		fatal(fmt.Errorf("end marker %q not found; WHATWG markup may have changed", endMarker))
	}
	return document[start : start+endRelative]
}

func keys(set map[string]bool) []string {
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func firstCell(row string) string {
	start := strings.Index(row, "<td")
	if start < 0 {
		return ""
	}
	rest := row[start+3:]
	if end := strings.Index(rest, "<td"); end >= 0 {
		return row[start : start+3+end]
	}
	return row[start:]
}

func validate(elements []string, elementSet map[string]bool, attributes []spec.Attribute, attributeSet map[string]bool) {
	if len(elements) < 100 || len(attributes) < 200 {
		fatal(fmt.Errorf("refusing suspicious result: %d elements, %d attributes", len(elements), len(attributes)))
	}
	for _, required := range []string{"a", "div", "html", "selectedcontent"} {
		if !elementSet[required] {
			fatal(fmt.Errorf("required element %q not found", required))
		}
	}
	for _, required := range []string{"class", "commandfor", "id", "onclick"} {
		if !attributeSet[required] {
			fatal(fmt.Errorf("required attribute %q not found", required))
		}
	}
	for _, name := range voidElements {
		if !elementSet[name] {
			fatal(fmt.Errorf("void element %q missing from element index", name))
		}
	}
}

func fatal(err error) { fmt.Fprintln(os.Stderr, "updatespec:", err); os.Exit(1) }
