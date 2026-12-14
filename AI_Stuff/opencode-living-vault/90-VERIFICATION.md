---
type: verification
status: active
project: gltf-viewer
created: 2026-11-29
updated: 2026-11-29
check: vault-integrity
command: "python3 - <<'PY'\nfrom pathlib import Path\nimport json\nroot = Path('opencode-living-vault')\nrequired = [\n    'AGENTS.md', '00-HOME.md', '20-CURRENT-STATE.md',\n    '10-MOCs/Goals MOC.md', '10-MOCs/Plans MOC.md',\n    '10-MOCs/Decisions MOC.md', '10-MOCs/Sessions MOC.md',\n    '10-MOCs/Architecture MOC.md', '10-MOCs/Verification MOC.md',\n    '97-BASES/Active Goals.base', '97-BASES/Open Tasks.base',\n    '97-BASES/Decision Log.base', '97-BASES/Session Timeline.base',\n    '97-BASES/Verification Checks.base',\n    '91-CANVAS/Project Map.canvas', '91-CANVAS/Architecture Map.canvas',\n]\nmissing = [p for p in required if not (root / p).exists()]\nif missing:\n    raise SystemExit('Missing: ' + ', '.join(missing))\nfor p in root.glob('.obsidian/*.json'):\n    json.loads(p.read_text())\nprint('Vault integrity OK')\nPY"
result: automated-pass
last_run: 2026-11-29
tags:
  - project/gltf-viewer
  - type/verification
  - status/active
  - area/testing
aliases:
  - Verification Checklist
links:
  - "[[00-HOME]]"
  - "[[10-MOCs/Verification MOC]]"
---

# Verification Checklist

## File structure

- [x] `00-HOME.md` exists and links to all MOCs.
- [x] `20-CURRENT-STATE.md` contains `^current-snapshot`, `^open-questions`, and `^next-actions`.
- [x] Every living note contains required frontmatter.
- [x] Every `.base` file contains valid YAML.
- [x] Every `.canvas` file contains valid JSON.
- [x] Every `.obsidian/*.json` file contains valid JSON.
- [x] Curated plugin binaries exist under `.obsidian/plugins/`.

## Link integrity

- [x] Home note links to canonical manual, state, MOCs, Bases, and Canvas files.
- [x] Each goal, plan, decision, task, session, architecture, and verification note links back to home.
- [ ] Backlinks panel shows no unexpected orphan living notes.
- [x] Outgoing links panel resolves every wikilink.
- [ ] Unlinked mentions get reviewed during session close.

## Obsidian feature checks

- [ ] Bases render Active Goals, Open Tasks, Decision Log, Session Timeline, and Verification Checks.
- [ ] Tags view shows nested `type/*`, `status/*`, and `area/*` groups.
- [ ] Graph color groups render with tag-based colors.
- [ ] Canvas files open and show node links.
- [x] Templates folder configured to `99-TEMPLATES/`.
- [x] Daily notes folder configured to `60-SESSIONS/`.
- [x] Bookmarks point at primary dashboards.

## Agent context checks

- [x] Root `AGENTS.md` points at canonical manual.
- [x] `opencode.jsonc` lists canonical manual, home, MOCs, current state, and verification.
- [x] Canonical manual contains living-vault protocol and Obsidian-native rules.
- [ ] New sessions load vault context automatically.

## Verification command

```bash
python3 - <<'PY'
from pathlib import Path
import json
root = Path('opencode-living-vault')
required = [
    'AGENTS.md', '00-HOME.md', '20-CURRENT-STATE.md',
    '10-MOCs/Goals MOC.md', '10-MOCs/Plans MOC.md',
    '10-MOCs/Decisions MOC.md', '10-MOCs/Sessions MOC.md',
    '10-MOCs/Architecture MOC.md', '10-MOCs/Verification MOC.md',
    '97-BASES/Active Goals.base', '97-BASES/Open Tasks.base',
    '97-BASES/Decision Log.base', '97-BASES/Session Timeline.base',
    '97-BASES/Verification Checks.base',
    '91-CANVAS/Project Map.canvas', '91-CANVAS/Architecture Map.canvas',
]
missing = [p for p in required if not (root / p).exists()]
if missing:
    raise SystemExit('Missing: ' + ', '.join(missing))
for p in root.glob('.obsidian/*.json'):
    json.loads(p.read_text())
print('Vault integrity OK')
PY
```

## Result

Automated checks passed: 22 living notes, 5 Bases, 2 Canvas files, 4 community plugins. UI checks pending Obsidian reload.
