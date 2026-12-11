# extractapi.go

## Overview

Declares the public API types and entrypoints for the extractapi package.

## Source Reference

- [View Source File](../../../../../../../skills/writing/documentation/primary/scripts/extractapi/extractapi.go)

## API Overview

| API Call | Description |
| --- | --- |
| Entry | Entry represents a single exported API call and its plain-English description. |
| Extract | Extract parses Go source code from src (named filename), writes a two-column Markdown table (API Call / Description) to w, and returns the parsed entries. |
| RenderTable | RenderTable formats a slice of Entry values as a two-column Markdown table containing only API Call and Description columns. |
