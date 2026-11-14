# How MUCHI Speaks

**English** · [Español](how-muchi-speaks.es.md)

MUCHI is a cat commenting on what happens. She says she has gone searching,
complains when a store has no stock, wakes when petted and changes her face
while speaking. This document explains the three parts behind that behavior
and why they are separate.

| Part | Question it answers | Location |
| --- | --- | --- |
| Catalog | What MUCHI can say | [`bff/constants/phrases.yaml`](../bff/constants/phrases.yaml) on the server |
| Bubble | What she says now, and who took the turn | [`MuchiPanel.jsx`](../frontend/src/components/MuchiPanel.jsx) |
| Sheet | What she looks like while saying it | [`MuchiSprite.jsx`](../frontend/src/components/MuchiSprite.jsx) |

All three share one vocabulary: five states. Text says `happy`, and the
sheet already knows which row that means.

## The Five States

State is the visual protocol. The server declares it in
[`bff/muchi/mtg/phrases.py`](../bff/muchi/mtg/phrases.py) as
`STATES = frozenset({"idle", "talk", "happy", "alert", "angry"})`;
the sprite sheet draws one row per state.

| State | When it appears | Row | Frames | Timing | Returns automatically |
| --- | --- | --- | --- | --- | --- |
| `idle` | Rest, and MUCHI cancelling a search | 0 | 16 | 130 ms | Loops |
| `talk` | Greetings and name suggestions | 1 | 6 | 90 ms | Loops |
| `happy` | Search submitted, petting, dark mode | 2 | 8 | 80 ms | Ends and signals |
| `alert` | Catalog nerves, light mode | 3 | 6 | 100 ms | Ends and signals |
| `angry` | Any failure MUCHI reports | 4 | 6 | 90 ms | Ends and signals |

Numbers live in [`frontend/src/shared/assets/muchi-sheets.json`](../frontend/src/shared/assets/muchi-sheets.json).
Changing `talk` timing means editing an `ms` value. The
[Sprite lab](muchi-sprite-lab.html) lets you inspect frames before editing the sheet.

A state the sheet does not draw falls back to `idle` before requesting a
nonexistent row. Without that guard, the film would move beyond the sheet
and leave MUCHI blank: malformed text would switch off the cat.

## The Catalog Lives on the Server

Everything MUCHI can say lives in one file. No phrase is compiled into
the frontend:

```yaml
every: 10
phrases:
  - state: angry
    phrases:
      - ¿Otra vez sin Stock? Grrr, las Tiendas se portan mal
greetings:
  - text: Miau, ¿en qué te ayudo?
    state: talk
```

These are the original Spanish phrases: a complaint about stock and a greeting.
`GET /api/muchi` returns the complete catalog: `every`, `phrases`,
`greetings`, `dark`, `light`, `nerd`, `libre` and `help`. The frontend requests
it once on mount alongside `/api/config` and stores it in `book`.

A new phrase should not require a frontend build or hosting deployment.
Text is content.

The server validates that content strictly. `build_phrase_book` requires
exactly eight keys, rejects empty groups, requires a positive integer for
`every` and rejects states outside the five. Validation happens on read:
`state: contenta` fails on the server with a clear error, before reaching
the browser and leaving MUCHI blank.

A missing file is not a failure: it returns an empty catalog and MUCHI
stays quiet. Messages decorate the product; they are not its function.

One group has two uses. MUCHI says `rayozz no la encontré` when petted;
the server also uses it as the `404` detail when a card does not exist.
[`bff/server/main.py`](../bff/server/main.py) finds it by text so the failure
sounds like the cat instead of the framework.

## Who Speaks and When

The bubble has three sources with strict precedence:

```mermaid
flowchart TD
    message["message · what happened in the App"]
    said["said · what MUCHI said on her own"]
    greeting["greeting · the Session greeting"]
    bubble["The Bubble"]

    message -->|"always wins"| bubble
    said -->|"when message is absent"| bubble
    greeting -->|"when both are absent"| bubble
    message -.->|"clears it on arrival"| said
```

`message` comes from [`App.jsx`](../frontend/src/App.jsx), set by
`say(text, mood)`. `said` starts inside the panel after petting or toggling
the light. The greeting is chosen once per session and remembered;
choosing on every render would change it whenever React repaints the panel.

A `watch` clears `said` when a `message` arrives. Otherwise, an old light
comment would reappear after a search, as though MUCHI were resuming a
conversation nobody was having.

These are all the triggers. Quoted speech below translates the Spanish UI:

| Event | What she says | State |
| --- | --- | --- |
| Search created | "Meow! I'm off to search" | `happy` |
| Search cancelled | "I've stopped searching" | `idle` |
| Submission failed | The failure message as received | `angry` |
| Search found no card | The failure message | `angry` |
| Search found similar names | "Were you looking for ‘…’?" | `talk` |
| Someone opened statistics | A phrase from `nerd` | `happy` |
| Someone touched or hovered over the open source notice | A phrase from `libre` | The group's state |
| Petting count reaches `every` (10) | A random phrase from `phrases` | The group's state |
| Dark mode enabled | One from `dark` | `happy` |
| Dark mode disabled | One from `light` | `alert` |

MUCHI jumps on every tap but speaks only every tenth one. The counter
appears from the third. A cat commenting on every click stops being funny
by the fourth.

## Three Channels

MUCHI speaking and the page issuing a notice are different things,
shown deliberately in different places:

| Channel | Content | Location |
| --- | --- | --- |
| Bubble | MUCHI's voice: opinion, greeting, comment | Inside the cat panel |
| Error notice | The operation failure, literal and actionable | `.mu-aviso.error`, below the form |
| Notes | What the API reports about the search | Above the offer list |

Submission failures use two channels at once. `error.value` gets the raw
text for anyone needing details, and `say(..., 'angry')` repeats it with
the cat's face. Someone looking for the cause finds it in its usual place;
someone just watching the screen still notices.

API notes carry a `level`. Only `warning` renders as a notice; others become
footnotes. Keeping yellow scarce preserves its meaning.

## The Alert That Opens the Dock

On mobile, MUCHI lives in a dock: a round corner button that expands on tap.
It starts closed because searchers want to see offers.

There is one explicit exception:

```js
watch(message, (said) => { if (said?.state === 'angry') dockOpen.value = true })
```

Only `angry` opens the dock automatically. Viewing a card does not open it
— MUCHI would cover what you asked to see — and neither does `happy`, which
fits in the bar. A failure is the only reason to take over that screen space.

Other speech is announced without expanding. When closed with something
said, the button has a corner dot (`.mu-muelle:not(.abierto).dijo`): MUCHI
signals she spoke and lets you decide when to read it.

## How Animation Works

### The Film and the Window

`muchi-sofi-sheet.png` has eight columns and five rows, inspired by the
orange cat in Sofi's reference. Each state has eight frames. The component
keeps a logical 24×24 window at scale 4 and slides the whole sheet beneath it.

- The row is selected by moving the film along Y.
- Frames advance along X with `steps()`, so the browser jumps between
  frames instead of interpolating. Without it, the drawing simply slides.
- Movement uses `transform`. Moving `background-position` resamples the
  sheet on each frame and can reveal a line from the row above on screens
  with fractional DPI. `transform` slides the already rasterized layer,
  and the window clips it cleanly.
- `background-size: 100% 100%` fits the sheet to the logical grid;
  `image-rendering: pixelated` preserves edges when scaling.

### Animations That End

Three states do not loop: `happy`, `alert` and `angry` have a beginning and
an end. Two details matter visually.

A finite animation runs one fewer frame. In a loop, jumping from last to
first reads as a cut; trimming the last lets the cycle close where it began.

A completed animation would freeze forever, so it signals completion:

```mermaid
sequenceDiagram
    participant Panel as MuchiPanel
    participant Sprite as MuchiSprite
    Panel->>Sprite: state = happy
    Sprite->>Sprite: run 7 Frames
    Sprite-->>Panel: @animationend → rested
    Panel->>Panel: petted = false
    Panel->>Sprite: state returns to the Bubble's State
```

Repeating the same state must animate again. React reuses an element if its
key stays unchanged, and a finished animation does not restart itself.
A `tick` increases on every state change to force a new element; without
it, the second consecutive pet would do nothing.

### The Other Four Animations

| Animation | Trigger | Implementation |
| --- | --- | --- |
| Jump (`mu-salta`) | Every Pet | 400 ms of `translateY`, released by `setTimeout` |
| Hearts (`mu-sube`) | "Muchi, ayudame!" (MUCHI, help me!) | Six emojis with random drift, rotation and delay |
| Progress bar | Every Poll | `transition: width .3s` on the percentage |
| Buttons | Hover | `translateY(-1px)` over 150 ms |

Hearts appear six at a time, each with its own `--desvio`, `--giro` and
`animationDelay`, so they do not rise in a straight list. Their layer uses
`pointer-events: none`, preventing them from covering the originating
button. Each is removed on completion, keeping the array from growing
forever while someone keeps pressing.

## For People Who Requested Less Motion

`prefers-reduced-motion: reduce` preserves information while reducing
movement. Each animation has a specific response:

| Animation | With reduced motion |
| --- | --- |
| MUCHI's sheet | Stays on the first frame, already a complete resting pose |
| Hearts | Hidden; the button still changes to "Gracias Muchi 💝" (thanks MUCHI) |
| Buttons | No `transition`; the state remains visible |

MUCHI still speaks, changes face with state and opens the dock on failure.
Only movement is lost, exactly as requested.

Needing no separate resting drawing is a sheet decision: frame 0 in every
row was drawn to work while still.

## Decisions and Limits

- App phrases are not multilingual yet. The catalog has one language.
  A second requires another YAML key and selection in `/api/muchi`,
  rather than a parallel file.
- The bubble has no history. It shows one thing and replaces it. A speech
  log would require another component and decision.
- Messages do not expire. They stay until replaced. A timer could remove
  a failure someone is still reading.
- The catalog is read once per process (`lru_cache`). Editing
  `phrases.yaml` in production requires restarting the service; in return,
  requests do not pay for disk reads.
- Five states are deliberately few. Each new state requires someone to
  draw another row in five coherent poses. The limit is illustration.

## Where to Look

1. [`bff/constants/phrases.yaml`](../bff/constants/phrases.yaml): everything MUCHI can say.
2. [`bff/muchi/mtg/phrases.py`](../bff/muchi/mtg/phrases.py): validation and invalid
   catalog behavior.
3. [`frontend/src/components/MuchiPanel.jsx`](../frontend/src/components/MuchiPanel.jsx):
   bubble precedence, petting and hearts.
4. [`frontend/src/components/MuchiSprite.jsx`](../frontend/src/components/MuchiSprite.jsx):
   film, `steps()` and the rest signal.
5. [`frontend/src/App.jsx`](../frontend/src/App.jsx): callers of `say` and the one
   line that opens the dock.
