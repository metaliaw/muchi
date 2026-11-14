# Two Languages, the Words Kept Outside

**English** · [Español](internationalization.es.md)

November 2026 · the site speaks Spanish and English, and the code does not know which

MUCHI had every sentence written where it was used: in the components, in the
BFF presenter, in the API client's errors. Adding a language would have meant
duplicating each of those lines. Now the code names a key and the words live
in catalogs, one file per language.

## Where Each Word Lives

| Who speaks | Catalog | Who reads it |
| --- | --- | --- |
| The interface | [`frontend/src/locales/es.json`](../frontend/src/locales/es.json) and `en.json` | [`shared/words.js`](../frontend/src/shared/words.js) |
| The server: pills, notices, errors | [`bff/constants/words.es.yaml`](../bff/constants/words.es.yaml) and `words.en.yaml` | [`muchi/words.py`](../bff/muchi/words.py) |
| MUCHI, the cat | [`bff/constants/phrases.yaml`](../bff/constants/phrases.yaml) and `phrases.en.yaml` | [`muchi/mtg/phrases.py`](../bff/muchi/mtg/phrases.py) |

There are three catalogs because there are three voices. The interface and
the server say functional things; the cat has character, and a person writes
her lines.

## How a Word Is Requested

In a component:

```jsx
const { t } = useWords()
<p>{t('offers.count', { count: 3 })}</p>   // "3 ofertas" or "3 offers"
```

On the server:

```python
say("notice.not_found", card=item.name)
```

Both functions follow the same three rules:

- **Slots.** `{name}` lets a value in.
- **Quantity.** With a `count` slot, the key `x` reads `x.one` or `x.other`.
- **Fallback.** A key missing in English is read from Spanish. In the
  interface, a key that exists nowhere is shown as itself: a lost word has to
  be seen, not left blank.

## How the Language Travels

```mermaid
sequenceDiagram
    participant P as Person
    participant F as Frontend
    participant B as BFF
    P->>F: presses ES or EN
    F->>F: saves muchi_idioma and changes <html lang>
    F->>B: every request carries Accept-Language
    B->>B: SpeakLocale sets the request's language
    B-->>F: pills, notices and phrases in that language
```

The language is chosen like this: what `localStorage` saved, else the first
one the browser prefers that MUCHI speaks, else Spanish.

On the server the language lives in a context variable. An ASGI middleware
sets it when the request arrives, and `say` reads it wherever it is needed.
That way the presenter and the API client carry no extra parameter.

## What Happens on a Switch

Whatever already arrived from the server came in the previous language. On a
switch, the frontend requests the cat's catalog and the visible search again,
and the offers are drawn anew. Copies chosen in that search are allocated again.

## What Is Not Translated

- **Data.** Card, store, set and game names arrive as the source publishes
  them.
- **Prices.** They keep Chilean formatting, `1.791`, in both languages: they
  are pesos and read as pesos.
- **Card language labels.** The MUCHI API declares them and they arrive in
  Spanish today.
- **MCP.** It answers in Spanish; an agent sends no `Accept-Language`.

## Adding a Language

1. Copy `es.json`, `words.es.yaml` and `phrases.yaml` under the new code and
   translate the values, never the keys.
2. Add the catalog to `CATALOGS` in `shared/words.js` and the code to `LOCALES`
   in `muchi/words.py`.
3. Add `locale.<code>` to every interface catalog.
4. Run `./test.sh`.

The tests compare the catalogs with each other: same keys, same slots. Another
one renders every component in every language and fails if a key is left
showing.

## What Remains Open

- The cat's English lines are a translated draft, not her voice. Someone still
  has to write them the way the originals were written.
- English tells one from many. A language with more plural forms would need
  more than `.one` and `.other`.
