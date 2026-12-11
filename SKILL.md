---
name: llm-hub
activation: always-on
description: Root hub skill that loads active always-on skills and routes agent tasks to the active on-demand SKILL.md via skills.json.
---

# LLM Hub

1. Read [skills.json](./skills.json) in this folder.
2. Load and follow every `SKILL.md` listed in `always_on`.
3. When a task matches any key in `tasks`, read and follow the `SKILL.md` pointed to by its value.
