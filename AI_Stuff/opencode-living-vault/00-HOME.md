---
type: home
status: active
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
tags:
  - project/gltf-viewer
  - type/home
  - status/active
aliases:
  - Home
  - Second Brain
links:
  - "[[AGENTS]]"
  - "[[20-CURRENT-STATE]]"
  - "[[10-MOCs/Goals MOC]]"
  - "[[10-MOCs/Decisions MOC]]"
---

# opencode-living-vault — Second Brain

Primary dashboard for project intent, status, decisions, plans, tasks, architecture, sessions, and verification. Source code lives outside this vault.

## Canonical Snapshot

![[20-CURRENT-STATE#Current snapshot]]

## Dashboards

- ![[97-BASES/Active Goals.base]]
- ![[97-BASES/Open Tasks.base]]
- ![[97-BASES/Decision Log.base]]
- ![[97-BASES/Session Timeline.base]]
- ![[97-BASES/Verification Checks.base]]

## MOCs

- [[10-MOCs/Goals MOC|Goals MOC]]
- [[10-MOCs/Plans MOC|Plans MOC]]
- [[10-MOCs/Decisions MOC|Decisions MOC]]
- [[10-MOCs/Sessions MOC|Sessions MOC]]
- [[10-MOCs/Architecture MOC|Architecture MOC]]
- [[10-MOCs/Verification MOC|Verification MOC]]

## Active Query

```dataview
TABLE status, priority, updated, next_action
FROM "30-GOALS"
WHERE status != "done" AND status != "archived"
SORT priority ASC, updated DESC
```

## Fresh Search Blocks

```query
tag:#status/active
```

```query
tag:#status/blocked
```

```query
tag:#type/decision
```

## Visual Maps

- [[91-CANVAS/Project Map.canvas|Project Map]]
- [[91-CANVAS/Architecture Map.canvas|Architecture Map]]

## Tag Taxonomy

```text
project/gltf-viewer
type/home, type/state, type/goal, type/plan, type/decision,
type/session, type/task, type/architecture, type/verification,
type/moc, type/canvas, type/base
status/backlog, status/active, status/blocked, status/accepted,
status/done, status/superseded, status/archived
priority/p0, priority/p1, priority/p2, priority/p3
area/viewer, area/loading, area/rendering, area/ui, area/testing, area/docs
```

## Operating Rules

- [[AGENTS|Canonical AGENTS manual]]
- [[90-VERIFICATION|Verification checklist]]

^home-index
