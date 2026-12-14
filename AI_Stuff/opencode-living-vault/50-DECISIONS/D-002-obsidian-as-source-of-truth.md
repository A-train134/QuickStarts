---
type: decision
status: accepted
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
decision_id: D-002
date: 2026-11-29
supersedes: []
superseded_by: []
tags:
  - project/gltf-viewer
  - type/decision
  - status/accepted
  - area/docs
aliases:
  - Vault Source Of Truth
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Decisions MOC]]"
  - "[[AGENTS]]"
---

# D-002 — Obsidian Vault Acts as Source of Truth

## Status

Accepted.

## Context

Every agent needs consistent project context. Conversation history is ephemeral and session-scoped. Files inside vault persist across agents and sessions.

## Decision

Vault acts as canonical source of truth for intent, status, decisions, plans, goals, tasks, session history, architecture, and verification. Source files remain canonical for implementation details.

## Consequences

- Canonical manual lives at `opencode-living-vault/AGENTS.md`.
- Home dashboard acts as entry point.
- Every substantive work block updates affected living notes before completion.
- Bases and Dataview derive dashboards from properties.
- Conflicts resolve through newest decision plus current state.

## Related

- [[D-001-code-outside-vault|D-001 — Code stays outside vault]]
- [[AGENTS|Canonical AGENTS manual]]
- [[90-VERIFICATION|Verification checklist]]
