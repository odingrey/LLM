# skillinstall.go

## Overview

Declares the public API types and entrypoints for the skillinstall package.

## Source Reference

- [View Source File](../../../../../../../skills/meta/skill-management/primary/scripts/skillinstall/skillinstall.go)

## API Overview

| API Call | Description |
| --- | --- |
| Config | Config configures the multi-flavor drop-in rule installer. |
| ActionResult | ActionResult reports the outcome for a single agent flavor. |
| Report | Report summarizes all drop-in rule files installed or removed. |
| Install | Install writes or removes standalone drop-in bridge rules and encodes Report to w. |
