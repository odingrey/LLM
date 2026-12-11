// Package extractapi provides the public API for extracting exported API calls
// and their human-readable descriptions from Go API source files.
package extractapi

import (
	"io"

	"example.com/llm/doc-generator/scripts/extractapi/impl"
)

// Entry represents a single exported API call and its plain-English description.
type Entry = impl.Entry

// Extract parses Go source code from src (named filename), writes a two-column
// Markdown table (API Call | Description) to w, and returns the parsed entries.
var Extract func(filename string, src io.Reader, w io.Writer) ([]Entry, error) = impl.Extract

// RenderTable formats a slice of Entry values as a two-column Markdown table
// containing only API Call and Description columns.
var RenderTable func(entries []Entry) string = impl.RenderTable
