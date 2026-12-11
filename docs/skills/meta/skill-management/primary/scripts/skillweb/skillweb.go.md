# skillweb.go

## Overview

Declares the public API types and entrypoints for the skillweb package.

## Source Reference

- [View Source File](../../../../../../../skills/meta/skill-management/primary/scripts/skillweb/skillweb.go)

## API Overview

| API Call | Description |
| --- | --- |
| Config | Config configures the localhost Skill Manager web server. |
| NewHandler | NewHandler constructs an http.Handler serving the dashboard UI and read/toggle API routes. |
| Serve | Serve binds a localhost HTTP listener, serves the Skill Manager UI, and shuts down when ctx cancels. |
