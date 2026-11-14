# Sealed Products

**English** · [Español](sealed-product.es.md)

MUCHI searched for single cards. A booster box seemed like the same thing
at another price, but its naming, grouping and image source are different.

The API learned `kind=sealed`. This document explains what changed on this
side of the boundary and, especially, what broke during testing. Almost
none of those failures belonged to sealed products. They already existed,
hidden by the fact that a single card has a catalog to query and a box does not.

The [API integration guide](api/README.md) points to the local client and
the response shapes these features depend on.

## The Catalog Is Chosen

The form has a "What to search" `fieldset` with two options, alongside
the existing match selector:

```text
Game:  [ Magic ▾ ]
What to search:  ( • Singles )  ( ○ Sealed products )
```

A search contains only cards or only boxes. Mixing them would require
deciding what each line means; text alone does not distinguish "Booster box"
from "Sol Ring".

`kind` travels in the URL with `match`, so resuming a box search does not
turn it into a card search. It is also remembered in `localStorage` with
the game.

### Sealed Does Not Force `includes`

It seemed obvious it should: no two stores name a box the same way, so
broad matching seemed the only useful option.

But this form's `wide` mode also trims the list to its first line, because
browsing a card family happens one at a time. A quantity-based box list is
as valid as a card list; forcing that mode would discard line 2 onward.

It is also unnecessary. The API already broadens every sealed query and
groups it by its key regardless of mode. The match `fieldset` is therefore
hidden for sealed products: it describes printings and derivatives,
neither of which an unopened box has.

## The Field Arrives Filled In

Every game and catalog combination has a default. All six were measured
against stores:

| | Cards | Sealed | Measured offers |
| --- | --- | --- | --- |
| Magic | `Sol Ring` | `Play Booster` | 32 |
| Pokémon | `Pikachu` | `Prismatic Evolutions Booster Bundle` | 3 |
| Yu-Gi-Oh | `Dark Magician` | `Booster Box` | 6 |

The measurements taught us that short names find more than long ones.
`Maze of Millennia Booster Box` times out; `Booster Box` returns six offers.
Chilean stores put the set first and spell it their own way, so the title
printed on the factory box finds nothing.

The example follows the game and catalog until someone writes their own
text. Their text takes precedence: changing games does not erase their list.

## Numbers Survive

The list parser trims a trailing standalone number because a card uses it
as a collector number: `1 Sol Ring (LTC) 344 *F*` requests one Sol Ring.

For a box, that number is part of its name.

```text
before:  'Set de Batalla 2024'  →  Order(1, 'Set de Batalla')
```

`strip_decorations` now splits its patterns into two groups. Markers — foil,
`#!Commander`, brackets — are always removed. Printing information — the
edition in parentheses and the number — is removed only for single cards.

## A Box Has No Card Catalog

`CardArt` requests images from the game's catalog. For a box, there is
nobody to ask: `/cards/metadata` knows cards.

For sealed products the panel makes no query and uses the store's photo.
Querying anyway would leave it at "Looking for the image…" forever.

Assisted search is hidden for the same reason: `/cards/autocomplete` does
not accept `kind`, and a search that never finds anything is worse than none.

## The Image Was Lost across Four Layers

This finding was the hardest to locate and the most instructive.

The API does send each offer's photo. Measured: 31 of 32 in Magic, 3 of 3
in Pokémon. Yet it never reached the browser, getting lost four times:

| Layer | What happened |
| --- | --- |
| `bff/muchi/api/client.py` | `build_offer` read twenty JSON fields, excluding `image` |
| `bff/muchi/mtg/search.py` | `SearchOffer` had nowhere to store it |
| `bff/server/presenter.py` | The row sent to the browser did not carry it either |
| `frontend/src/components/OfferList.jsx` | The frontend looked in `offer.metadata.image`, where the API never puts it |

None had been noticed because single cards did not need that field:
`CardArt` fetched their images independently from the catalog. The gap
had always existed and appeared only when something had no catalog.

`image` deliberately became the last field in `SearchOffer`: some tests
construct offers by position.

## Saying "There Are None" Claims Knowledge We Lack

A screen showed these together:

```text
Bloomburrow Play Booster: could not query lacripta.cl; its offers are missing.
No offers to display.
```

The first line reports failure; the second reports absence. With unanswered
sources, that absence is actually missing information.

The contract already said a nonempty `faults` list means an incomplete
response. The interface displayed that alongside its contradiction.

Now, when notices of level `warning` exist, the text changes:

> No offers arrived, and some sources did not respond. Missing offers may
> still exist: try again in a while.

It uses the existing `notices`, without changing the contract or proxy.

## The Disappearing Field

Polling returned `502` every cycle with "the response does not satisfy the
API contract" and no hint about which field failed.

Two fields declared required by the API were absent: `sequence` had
`omitempty`, disappearing at zero, and `offers` arrived as `null` instead
of an empty list when an item found nothing. Both are normal states for
an item still running or not found.

`build_results` now reads them tolerantly, and `parse_reply` names the field:

```text
The response does not satisfy the API contract: missing field “sequence”.
```

That was the information needed to fix it, and the message had hidden it.

> The API response was also corrected to preserve these required fields. The
> client-side contract handling is documented in [API Integration](api/README.md).

## What Remains Open

- No real sealed search has been run from the interface. Everything here
  was verified by calling the API directly. We still need to open the UI,
  submit a box list and see the photo in the side panel.
- Three of six Yu-Gi-Oh offers arrive without photos. Those stores do not
  publish them, so none can be supplied without inventing one. The panel
  already handles it: without `image`, it renders nothing.
- The cart has never been tested with boxes. It should work the same way —
  quantities are quantities — but that remains an assumption, not a measurement.
