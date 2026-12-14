---
type: architecture
status: active
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
component: workspace-and-vault
source_paths:
  - "AGENTS.md"
  - "opencode.jsonc"
  - "opencode-living-vault/AGENTS.md"
  - "opencode-living-vault/00-HOME.md"
verification: "[[90-VERIFICATION]]"
tags:
  - project/gltf-viewer
  - type/architecture
  - status/active
  - area/docs
aliases:
  - System Map
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Architecture MOC]]"
  - "[[91-CANVAS/Architecture Map.canvas]]"
---

# A-001 — System Map

## Layers

| Layer | Location | Responsibility |
| --- | --- | --- |
| Workspace bootstrap | `AGENTS.md` | Root-level agent entry point |
| Agent context config | `opencode.jsonc` | Automatic loading of canonical vault docs |
| Canonical manual | `opencode-living-vault/AGENTS.md` | Living-vault protocol and response rules |
| Dashboard | `opencode-living-vault/00-HOME.md` | MOC, embeds, queries, navigation |
| Living notes | `10-MOCs/` through `90-VERIFICATION/` | Intent, status, history, verification |
| Dashboards | `97-BASES/*.base` | Property-driven views |
| Visual maps | `91-CANVAS/*.canvas` | Project and architecture navigation |
| Obsidian config | `.obsidian/` | Core plugins, community plugins, graph, templates |

## Boundaries

- Code root stays outside vault per [[D-001-code-outside-vault|D-001]].
- Vault acts as canonical context per [[D-002-obsidian-as-source-of-truth|D-002]].
- Source of truth for intent stays in notes.
- Source of truth for implementation stays in code.

## Visual map

- [[91-CANVAS/Architecture Map.canvas|Architecture Map canvas]]

## Verification

- [[90-VERIFICATION|Verification checklist]]
