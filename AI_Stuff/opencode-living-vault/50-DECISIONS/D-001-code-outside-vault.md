---
type: decision
status: accepted
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
decision_id: D-001
date: 2026-11-29
supersedes: []
superseded_by: []
tags:
  - project/gltf-viewer
  - type/decision
  - status/accepted
  - area/docs
aliases:
  - Code Outside Vault
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Decisions MOC]]"
  - "[[G-002-gltf-viewer-scaffold]]"
---

# D-001 — Code Stays Outside Vault

## Status

Accepted.

## Context

Obsidian indexes vault contents. Source trees, dependencies, generated files, and binary artifacts would clutter graph, search, tags, and sync.

## Decision

Application code stays outside `opencode-living-vault/`. Vault stores intent, status, plans, decisions, tasks, session history, architecture notes, and verification records.

## Consequences

- Search and graph remain focused on knowledge notes.
- Build artifacts stay independent of Obsidian.
- Code paths get referenced from vault notes instead of duplicated.
- Project repository can include vault as a notes folder, but vault root never becomes code root.

## Related

- [[D-002-obsidian-as-source-of-truth|D-002 — Obsidian vault acts as source of truth]]
- [[P-002-gltf-viewer-scaffold|P-002 — glTF viewer scaffold]]
