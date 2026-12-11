# docsync.go

## Overview

Declares the public API types and entrypoints for the docsync package.

## Source Reference

- [View Source File](../../../../../../../skills/writing/documentation/primary/scripts/docsync/docsync.go)

## API Overview

| API Call | Description |
| --- | --- |
| Config | Config defines the settings for synchronizing or auditing root docs/. |
| Report | Report summarizes synchronized files and any documentation rule violations. |
| Sync | Sync walks RootDir, reads optional JSON file summaries from r, generates or validates mirrored human docs under <root>/docs/, and writes Report to w. |
| DocRelPath | DocRelPath computes the relative path inside docs/ for a given file relative to the framework root. |
