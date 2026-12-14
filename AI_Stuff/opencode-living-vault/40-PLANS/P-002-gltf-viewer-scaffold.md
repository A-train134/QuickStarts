---
type: plan
status: active
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
plan_id: P-002
goal: "[[G-002-gltf-viewer-scaffold]]"
phase: design
milestone: "Project skeleton ready"
tags:
  - project/gltf-viewer
  - type/plan
  - status/active
  - area/viewer
aliases:
  - Viewer Scaffold Plan
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Plans MOC]]"
  - "[[G-002-gltf-viewer-scaffold]]"
  - "[[D-001-code-outside-vault]]"
---

# P-002 — glTF Viewer Scaffold

## Constraints

- Source code stays outside vault.
- Vault receives updates at every phase boundary.
- No generated artifacts enter vault.

## Phases

- [ ] Select frontend stack.
- [ ] Create project skeleton at repository root or dedicated project folder outside vault.
- [ ] Add build, typecheck, and dev commands.
- [ ] Add minimal renderer.
- [ ] Add sample model loading path.
- [ ] Update [[80-ARCHITECTURE/A-001-system-map|A-001 system map]].
- [ ] Update [[90-VERIFICATION|verification checklist]].

## Decisions feeding plan

- [[D-001-code-outside-vault|D-001 — Code stays outside vault]]
- [[D-002-obsidian-as-source-of-truth|D-002 — Vault acts as source of truth]]

## Next action

Select frontend stack and create project skeleton.
