# Agon brand

## Idea

*Agon* (ἀγών) is the Greek word for a contest, and for the struggle of preparing for one.
Agon the app is the training log for that preparation: it records the work and tells the
athlete plainly what it adds up to.

## Mark

The mark is an alpha built from two parts:

- **The stride.** A long trailing leg and a steep front leg, leaning into the run.
- **The climb.** The crossbar. Archaic Greek inscriptions often cut the alpha with a
  slanted crossbar; here it rises from left to right and runs out past the letter.

| File | Use |
| --- | --- |
| `agon-wordmark-light.svg`, `agon-wordmark-dark.svg` | The name, with the mark as its A. First choice wherever it fits. |
| `agon-mark-light.svg`, `agon-mark-dark.svg` | The mark alone, when the name is already nearby or there is no room. |
| `agon-icon.svg` | The mark on a glaze tile, for app icons and avatars. |

`light` and `dark` name the background the file is for.

Rules:

- Keep clear space around it of at least the width of the climb's right end (about a
  quarter of the mark's height).
- Minimum height: 16px for the mark, 14px for the wordmark.
- The climb is always clay and the letter is always glaze or marble. In a single colour,
  make both parts the same colour; the gap keeps them apart.
- Do not outline, rotate, add a gradient or shadow, or set the mark next to a second "A".

## Colour

| Name | Light | Dark | Role | Token |
| --- | --- | --- | --- | --- |
| Glaze | `#10201d` | `#0d1614` | Text on light, ground on dark | `--ink` / `--bg` |
| Marble | `#f1f5f3` | `#edf3f1` | Ground on light, text on dark | `--bg` / `--ink` |
| Patina | `#0f6b5c` | `#2fae98` | Everything you can act on: buttons, links, selection | `--accent` |
| Clay | `#cf5229` | `#e8683c` | Signature only: the mark and the climb | `--clay` |

The icon files use glaze `#10201d`, marble `#f3f6f4` and clay `#e8683c`.

Clay is the colour of the running track and of Attic pottery. It is scarce on purpose:
it never carries data, status or an action, because it sits too close to the warning and
danger colours. It is for shapes, not text (about 4.3:1 on white).

All values live in `app/src/shared/styles/tokens.css`. Charts use `--chart-*`.

## Type

One family, **Archivo** (variable, SIL Open Font License), bundled with the app so nothing
is fetched from a third party.

- **Display**: page and card titles and headline figures. Width 114%, weight 720
  (`--display-width`, `--display-weight`).
- **Text**: everything else, normal width, 400 to 650.
- Figures in columns use `font-variant-numeric: tabular-nums`.

## The climb as a motif

The slanted bar is also the one ornament in the interface (`clip-path: var(--climb)` on a
clay background). It marks where you are: the eyebrow above a page title and the current
item in the sidebar. While something loads, the mark draws its climb.

Use it at most once per region. It is not a bullet, a divider or a chart element.

## Voice

Agon talks like a good coach: brief, specific, on your side, never loud.

- **Lead with the fact, then what to do.** "Sharp increase. Consider an easier week."
- **Use the athlete's words.** Training, session, rep, pace, easy week. Not "asset",
  "record" or "item". An uploaded activity is a *training*; a planned one is a *session*.
- **Say what you do not know.** "Not enough recent runs to predict race times."
- **No hype and no guilt.** No exclamation marks, streak-shaming or "crush it".
- **A light sporting phrase is welcome when nothing is at stake.** The 404 page says
  "You're off course". Data loss and failed uploads get plain words.

## Changing the assets

The geometry appears in three places; change them together:

- `app/src/shared/components/Brand.tsx` (in the app, follows the theme)
- `docs/brand/*.svg` (masters)
- `app/public/favicon.svg` (larger mark in its tile, for 16px)

The bitmaps in `app/public/` are exports: `favicon.ico` (16, 32, 48) from `favicon.svg`;
`icon-192.png` and `icon-512.png` from `agon-icon.svg`; `apple-touch-icon.png` (180) from
the same with square corners; `icon-maskable-512.png` square with the mark scaled to 62%,
so it survives Android's circular crop.
