---
type: decision
status: accepted
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
decision_id: D-003
date: 2026-11-29
supersedes: []
superseded_by: []
tags:
  - project/gltf-viewer
  - type/decision
  - status/accepted
  - area/docs
aliases:
  - Vault Rename
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Decisions MOC]]"
---

# D-003 — Vault Renamed to opencode-living-vault

## Status

Accepted.

## Context

The prior vault folder name described the original project focus. Agent context, Obsidian configuration, living notes, and verification commands reference the vault folder name.

## Decision

Vault folder name and every exact reference become `opencode-living-vault`.

## Consequences

- Vault root: `opencode-living-vault/`
- Root bootstrap and `opencode.jsonc` instruction paths updated.
- Canonical manual, notes, session log, architecture map, and verification command updated.
- Old exact name no longer appears in workspace text files.
- Decision recorded here as canonical rename record.

## Related

- [[D-002-obsidian-as-source-of-truth|D-002 — Vault acts as source of truth]]
- [[AGENTS|Canonical AGENTS manual]]
- [[90-VERIFICATION|Verification checklist]]

^decision-record
