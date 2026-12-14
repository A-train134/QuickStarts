---
type: verification
status: active
project: gltf-viewer
created: <% tp.date.now("YYYY-MM-DD") %>
updated: <% tp.date.now("YYYY-MM-DD") %>
check: <% tp.system.prompt("Check name") %>
command: "<% tp.system.prompt('Verification command') %>"
result: pending
last_run: <% tp.date.now("YYYY-MM-DD") %>
tags:
  - project/gltf-viewer
  - type/verification
  - status/active
  - area/testing
aliases: []
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Verification MOC]]"
---

# <% tp.file.title %>

## Checks

- [ ]

## Command

```bash

```

## Result

Pending until command execution completes.
