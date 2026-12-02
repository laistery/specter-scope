# Adding a skin

A skin is five drawing functions. Everything else (the seven states, the panel, the views, the reactions, the menu) is shared,
because every skin is driven by the same numbers.

## The numbers you draw from

`rig` (eased towards the current state, each between about -1.3 and 1.3):

| name | meaning |
|---|---|
| `eyeOpen` | 0 closed, 1 open, above 1 wide |
| `smile` | -1 frown, 0 flat, 1 big smile |
| `mouthOpen` | 0 closed, 1 wide open |
| `brow` | tilt of the brows or lids, negative = alarmed |
| `sweat` | drop on the forehead |
| `crack` | 0..1 how broken the surface looks |
| `glow` | 0..1 eyes glow red |
| `hollow` | 0..1 eyes go empty (possessed) |
| `ghost`, `offline`, `dim` | 0..1 whole-body fading (the page tints your layer; you do not draw it) |
| `hat` | -1 perked up, +1 drooping: for hats, stems, ears, loose bandage ends |
| `zzz` | 0..1 asleep |
| `shake`, `float` | alarm shake, possessed levitation (the page moves the whole body) |
| `pale` | low quota: draw a pale wash over the face, nothing else |

`fx` (brief reactions, decay by themselves): `fx.pulse` a call finished, `fx.flinch` a call failed, `fx.cheer` something worked. Values go up to 1.5 in Show.

## The five parts

```js
SKINS.mything = {
  id: 'mything', name: 'My thing',
  crumb: 'colourName',     // bits that fall off when he flinches
  zzz: 'colourName',       // the sleeping z's
  crack: 'colourName',     // optional: colour of cracks (default 'crack')
  visible: 'colourName',   // the colour that must stand out from a dark backdrop
  body(c) {},              // torso, drawn behind the panel, in the 640x424 space
  arm(c, x0, y0, x1, y1) {},   // one arm; the hands are at (108,214) and (532,214)
  head(c, t) {},           // head and face; HEAD is the centre {x:320, y:132}
  topper(c, t) {},         // hat, stem, ears... drawn after the head
  hand(c, h, tap) {}       // one hand, in front of the panel; tap is its small bob
};
```
Use the helpers: `col('name', alpha)` for colours, `sweatDrop(c, t)`, `drawCracks(c)`, `blinkAmt(t)`, `TWO_PI`, `clamp01`.
**Never write a colour literal in a drawing function.** Add names to `C`.

## Colours

Inside the block between `/*COLORS-BEGIN*/` and `/*COLORS-END*/`:
1. Add every colour your skin uses to `C`.
2. Add `VARIANTS.mything` with four entries `{ id, name, c: {...overrides} }`. The first has `c: {}`. The other three override at least three colours each.
3. The `visible` colour of every variant must have a contrast of at least 2.5 : 1 with the dark backdrop.

## Register it

1. Add the id to `SKIN_ORDER` (the default stays the pumpkin).
2. Add it, with its variants, to `app/specterscope/skincatalog.go` so the right-click menu lists it. `TestSkinCatalogMatchesThePage` fails until the page and the menu agree.
3. Run `pwsh scripts/test-all.ps1`. The page's self-test checks that the skin has all five parts, names only colours that exist, and **draws in every state, in every colour, also with every reaction at full strength**, painting enough pixels.
4. Look at it: `web/index.html?skin=mything&state=alarm`, then `asleep`, `uneasy`, `ghost`, `offline`; then `&variant=...`. Try `&fxhold=cheer` and `&fxhold=flinch` to see the reactions held on.

## Habits that worked

- Draw eyes, mouth and brows from the numbers rather than per state. Then every state works the moment the numbers are right.
- Give each reaction one visible, skin-specific move (the pumpkin's candle, the cat's ears, the mummy's loose end, the gingerbread's hat), and let the shared hand pat and falling bits do the rest.
- Keep the silhouette different from the others: it should be recognisable at 180 x 100 pixels.
- Black or very dark characters need a light rim (the cat has one) so they read on a dark desktop, and dark outlines so they read on a light one.
