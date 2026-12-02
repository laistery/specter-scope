---
inclusion: fileMatch
fileMatchPattern: 'web/**'
---

# Adding or changing a skin

A skin is five drawing functions, all driven by the same numbers (`rig`, `fx`), so the state machine, panel and views never change.
Full guide: `docs/ADDING_A_SKIN.md`.

1. In `web/index.html` add `SKINS.<id> = { id, name, crumb, zzz, crack?, visible, body, arm, head, topper, hand }`.
   - `crumb`, `zzz`, `crack`, `visible` are **colour names** that must exist in `C`.
   - `visible` is the colour that must stand out from the dark backdrop (contrast of at least 2.5 : 1).
2. Add the colours it needs to `C` and a `VARIANTS.<id>` list of **four** variants inside the colour block. The first changes nothing; the others override at least three colours.
3. Add the id to `SKIN_ORDER`.
4. Use the rig: `rig.eyeOpen smile mouthOpen brow sweat crack glow hollow ghost offline hat zzz dim shake float pale` and the reaction channels `fx.pulse fx.flinch fx.cheer`. Do not invent states.
5. Add the skin and its colours to `app/specterscope/skincatalog.go` (the menu). `TestSkinCatalogMatchesThePage` fails until they agree.
6. Run `pwsh scripts/test-all.ps1`. The self-test draws every skin x variant x state, also with every reaction at full strength.
7. Look at it: `web/index.html?skin=<id>&state=alarm`, then the other states and the other colours.
