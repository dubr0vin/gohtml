// Package spec defines the checked-in snapshot consumed by code generation.
package spec

type Attribute struct {
	Name     string   `json:"name"`
	Boolean  bool     `json:"boolean,omitempty"`
	Global   bool     `json:"global,omitempty"`
	Elements []string `json:"elements,omitempty"`
}

type Manifest struct {
	Source      string      `json:"source"`
	LastUpdated string      `json:"last_updated"`
	Elements    []string    `json:"elements"`
	Void        []string    `json:"void_elements"`
	Attributes  []Attribute `json:"attributes"`
}
