#!/usr/bin/env bash
set -euo pipefail

LLM_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$LLM_ROOT/skills/meta/skill-management/primary/scripts"
exec go run ./cmd/skillinstall/main.go -root "$LLM_ROOT" -uninstall "$@"
