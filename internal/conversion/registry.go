package conversion

import (
	"fmt"
	"slices"
)

// Route represents an approved conversion direction.

type Route struct {
	SourceFormat  string
	TargetFormat  string
	Module        string
	Bidirectional bool
	Dependencies  []string
	Converter     Converter
}

// Registry stores the approved conversion directions.
type Registry struct {
	routes []Route
}

// NewRegistry initializes the static conversion registry.
func NewRegistry() *Registry {
	registry := &Registry{}

	add := func(module, source, target string, bidirectional bool, dependencies ...string) {
		registry.routes = append(registry.routes, Route{
			SourceFormat:  source,
			TargetFormat:  target,
			Module:        module,
			Bidirectional: bidirectional,
			Dependencies:  slices.Clone(dependencies),
		})

		if bidirectional {
			registry.routes = append(registry.routes, Route{
				SourceFormat:  target,
				TargetFormat:  source,
				Module:        module,
				Bidirectional: true,
				Dependencies:  slices.Clone(dependencies),
			})
		}
	}

	// Image conversions (6 directions).
	add("image", "png", "jpg", true, "imagemagick")
	add("image", "png", "webp", true, "imagemagick")
	add("image", "jpg", "webp", true, "imagemagick")

	// Vector conversions (5 directions).
	add("vector", "png", "svg", false, "vtracer")
	add("vector", "jpg", "svg", false, "vtracer")
	add("vector", "svg", "png", false, "imagemagick")
	add("vector", "svg", "jpg", false, "imagemagick")
	add("vector", "svg", "webp", false, "imagemagick")

	// Icon conversions (3 directions).
	add("icon", "png", "ico", false, "imagemagick")
	add("icon", "svg", "ico", false, "imagemagick")
	add("icon", "ico", "png", false, "imagemagick")

	// Structured data conversions (10 directions).
	add("structured", "json", "yaml", true)
	add("structured", "json", "xml", true)
	add("structured", "json", "csv", true)
	add("structured", "json", "toml", true)
	add("structured", "yaml", "toml", true)

	// Document conversions (10 directions).
	add("document", "docx", "pdf", false, "libreoffice")
	add("document", "pdf", "docx", false, "python", "pdf2docx", "pymupdf")
	add("document", "md", "pdf", false, "pandoc", "libreoffice")
	add("document", "md", "html", false, "pandoc")
	add("document", "md", "docx", false, "pandoc")
	add("document", "html", "pdf", false, "libreoffice")
	add("document", "html", "md", false, "pandoc")
	add("document", "txt", "pdf", false, "libreoffice")
	add("document", "pdf", "txt", false, "python", "pymupdf")
	add("document", "docx", "txt", false, "pandoc")

	// Spreadsheet conversions (5 directions).
	add("spreadsheet", "xlsx", "csv", true)
	add("spreadsheet", "xlsx", "json", true)
	add("spreadsheet", "xlsx", "pdf", false, "libreoffice")

	return registry
}

// Register binds a converter to an approved conversion direction.
func (r *Registry) Register(source, target string, converter Converter) error {
	if converter == nil {
		return fmt.Errorf("converter cannot be nil")
	}

	for i := range r.routes {
		route := &r.routes[i]

		if route.SourceFormat == source && route.TargetFormat == target {
			if route.Converter != nil {
				return fmt.Errorf("converter already registered: %s -> %s", source, target)
			}

			route.Converter = converter
			return nil
		}
	}

	return fmt.Errorf("unsupported conversion: %s -> %s", source, target)
}

// Lookup returns an approved conversion direction.
func (r *Registry) Lookup(source, target string) (Route, bool) {
	for _, route := range r.routes {
		if route.SourceFormat == source && route.TargetFormat == target {
			route.Dependencies = slices.Clone(route.Dependencies)
			return route, true
		}
	}

	return Route{}, false
}

// Routes returns a copy of all approved conversion directions.
func (r *Registry) Routes() []Route {
	routes := slices.Clone(r.routes)

	for i := range routes {
		routes[i].Dependencies = slices.Clone(routes[i].Dependencies)
	}

	return routes
}
