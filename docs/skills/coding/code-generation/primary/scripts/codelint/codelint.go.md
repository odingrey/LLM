# codelint.go

## Overview

Declares the public API types and entrypoints for the codelint package.

## Source Reference

- [View Source File](../../../../../../../skills/coding/code-generation/primary/scripts/codelint/codelint.go)

## API Overview

| API Call | Description |
| --- | --- |
| Config | Config defines the settings for running the Go code linter. |
| Report | Report contains the results and any rule violations discovered by Lint. |
| Lint | Lint reads optional JSON Config overrides from r, inspects ScriptsDir, writes Report as JSON to w, and returns the Report. |
