# AGENTS.md - skills

## Folder Overview

Root directory containing always-on and on-demand agent skills.

## Subfolders

- `coding/`: On-demand skill category for software planning, engineering workflows, and code generation.
- `coding/code-generation/`: Subcategory for Go code generation, scaffolding, and structural linting skills.
- `coding/code-generation/primary/`: Primary baseline skill variant for coding/code-generation.
- `coding/code-generation/primary/scripts/`: Go automation scripts and packages for factual processing and validation.
- `coding/code-generation/primary/scripts/cmd/`: Command-line entrypoints for pipeable Go scripts.
- `coding/code-generation/primary/scripts/cmd/codelint/`: CLI entrypoint package for the codelint command.
- `coding/code-generation/primary/scripts/cmd/codelint/impl/`: Concrete implementation and unit tests for the codelint package.
- `coding/code-generation/primary/scripts/cmd/scaffoldpkg/`: CLI entrypoint package for the scaffoldpkg command.
- `coding/code-generation/primary/scripts/cmd/scaffoldpkg/impl/`: Concrete implementation and unit tests for the scaffoldpkg package.
- `coding/code-generation/primary/scripts/codelint/`: Public API package for codelint.
- `coding/code-generation/primary/scripts/codelint/impl/`: Concrete implementation and unit tests for the codelint package.
- `coding/code-generation/primary/scripts/scaffoldpkg/`: Public API package for scaffoldpkg.
- `coding/code-generation/primary/scripts/scaffoldpkg/impl/`: Concrete implementation and unit tests for the scaffoldpkg package.
- `coding/engineering-workflow/`: Subcategory for plan execution, Git branching, TDD, and code review workflow skills.
- `coding/engineering-workflow/primary/`: Primary baseline skill variant for coding/engineering-workflow.
- `coding/planning/`: Subcategory for architecture design, project phasing, and specification planning skills.
- `coding/planning/primary/`: Primary baseline skill variant for coding/planning.
- `meta/`: On-demand skill category for authoring, auditing, and managing framework skills.
- `meta/skill-management/`: Subcategory for toggling active skills, promoting alternatives, and running the skill dashboard.
- `meta/skill-management/primary/`: Primary baseline skill variant for meta/skill-management.
- `meta/skill-management/primary/scripts/`: Go automation scripts and packages for factual processing and validation.
- `meta/skill-management/primary/scripts/cmd/`: Command-line entrypoints for pipeable Go scripts.
- `meta/skill-management/primary/scripts/cmd/skillinstall/`: CLI entrypoint package for the skillinstall command.
- `meta/skill-management/primary/scripts/cmd/skillinstall/impl/`: Concrete implementation and unit tests for the skillinstall package.
- `meta/skill-management/primary/scripts/cmd/skillmgr/`: CLI entrypoint package for the skillmgr command.
- `meta/skill-management/primary/scripts/cmd/skillmgr/impl/`: Concrete implementation and unit tests for the skillmgr package.
- `meta/skill-management/primary/scripts/cmd/skillweb/`: CLI entrypoint package for the skillweb command.
- `meta/skill-management/primary/scripts/cmd/skillweb/impl/`: Concrete implementation and unit tests for the skillweb package.
- `meta/skill-management/primary/scripts/skillinstall/`: Public API package for skillinstall.
- `meta/skill-management/primary/scripts/skillinstall/impl/`: Concrete implementation and unit tests for the skillinstall package.
- `meta/skill-management/primary/scripts/skillmgr/`: Public API package for skillmgr.
- `meta/skill-management/primary/scripts/skillmgr/impl/`: Concrete implementation and unit tests for the skillmgr package.
- `meta/skill-management/primary/scripts/skillweb/`: Public API package for skillweb.
- `meta/skill-management/primary/scripts/skillweb/impl/`: Concrete implementation and unit tests for the skillweb package.
- `meta/skill-writing/`: Subcategory for creating, scaffolding, and auditing LLM2 skills.
- `meta/skill-writing/primary/`: Primary baseline skill variant for meta/skill-writing.
- `meta/skill-writing/primary/scripts/`: Go automation scripts and packages for factual processing and validation.
- `meta/skill-writing/primary/scripts/agentstree/`: Public API package for agentstree.
- `meta/skill-writing/primary/scripts/agentstree/impl/`: Concrete implementation and unit tests for the agentstree package.
- `meta/skill-writing/primary/scripts/cmd/`: Command-line entrypoints for pipeable Go scripts.
- `meta/skill-writing/primary/scripts/cmd/agentstree/`: CLI entrypoint package for the agentstree command.
- `meta/skill-writing/primary/scripts/cmd/agentstree/impl/`: Concrete implementation and unit tests for the agentstree package.
- `meta/skill-writing/primary/scripts/cmd/skillaudit/`: CLI entrypoint package for the skillaudit command.
- `meta/skill-writing/primary/scripts/cmd/skillaudit/impl/`: Concrete implementation and unit tests for the skillaudit package.
- `meta/skill-writing/primary/scripts/cmd/skillinit/`: CLI entrypoint package for the skillinit command.
- `meta/skill-writing/primary/scripts/cmd/skillinit/impl/`: Concrete implementation and unit tests for the skillinit package.
- `meta/skill-writing/primary/scripts/skillaudit/`: Public API package for skillaudit.
- `meta/skill-writing/primary/scripts/skillaudit/impl/`: Concrete implementation and unit tests for the skillaudit package.
- `meta/skill-writing/primary/scripts/skillinit/`: Public API package for skillinit.
- `meta/skill-writing/primary/scripts/skillinit/impl/`: Concrete implementation and unit tests for the skillinit package.
- `writing/`: On-demand skill category for human-readable documentation and prose skills.
- `writing/documentation/`: Subcategory for human-readable documentation, API extraction, and mirrored docs skills.
- `writing/documentation/primary/`: Primary baseline skill variant for writing/documentation.
- `writing/documentation/primary/scripts/`: Go automation scripts and packages for factual processing and validation.
- `writing/documentation/primary/scripts/cmd/`: Command-line entrypoints for pipeable Go scripts.
- `writing/documentation/primary/scripts/cmd/docsync/`: CLI entrypoint package for the docsync command.
- `writing/documentation/primary/scripts/cmd/docsync/impl/`: Concrete implementation and unit tests for the docsync package.
- `writing/documentation/primary/scripts/cmd/extractapi/`: CLI entrypoint package for the extractapi command.
- `writing/documentation/primary/scripts/cmd/extractapi/impl/`: Concrete implementation and unit tests for the extractapi package.
- `writing/documentation/primary/scripts/docsync/`: Public API package for docsync.
- `writing/documentation/primary/scripts/docsync/impl/`: Concrete implementation and unit tests for the docsync package.
- `writing/documentation/primary/scripts/extractapi/`: Public API package for extractapi.
- `writing/documentation/primary/scripts/extractapi/impl/`: Concrete implementation and unit tests for the extractapi package.
