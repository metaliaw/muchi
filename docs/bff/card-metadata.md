# Card Metadata Resolves a Printing for Display

**English** · [Español](card-metadata.es.md)

`GET /api/card/metadata` returns game, language, edition and foil-specific metadata for a selected card identity. The interface can display a printing from the same catalog rules used by search.

The route is implemented by [`read_card_metadata`](../../bff/server/main.py).
