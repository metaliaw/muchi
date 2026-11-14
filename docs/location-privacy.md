# The Location That Never Leaves the Browser

**English** · [Español](location-privacy.es.md)

October 2026 · how MUCHI sorts by proximity without knowing where you are

MUCHI sorts offers from nearest to farthest, and that needs a point: where
the buyer is. **MUCHI does not use your location on its servers**: the point
does not travel to them. It is asked from the browser, used on the screen and
lost when the tab closes.

This document tells the mechanism, what it guarantees and what it does not.

## Location is Asked, never Taken

The browser decides. MUCHI calls `navigator.geolocation` and the browser asks
the person; without their permission there is no point. Denied, unavailable or
slow all say the same: no origin.

The question happens when offers load, because "Near me" is the default order.
If the answer is no, the order stays by price and a notice says so: "I could
not tell where you are". Nothing breaks and nothing insists.

Three options ask for the least, in [`nearby.js`](../frontend/src/shared/nearby.js):

| Option | Value | Why |
| --- | --- | --- |
| `enableHighAccuracy` | `false` | A city is enough to know which store is close; fine precision costs battery and never changes the order. |
| `timeout` | 8 seconds | A slow answer is a no answer. |
| `maximumAge` | 10 minutes | The browser reuses its last reading instead of measuring again. |

## The Journey of a Point

```mermaid
sequenceDiagram
    participant P as Person
    participant N as Browser
    participant F as Frontend (OfferList)
    participant B as BFF

    B-->>F: offers, each with its Store's location
    F->>N: askLocation()
    N->>P: Share your location?
    P-->>N: Allow
    N-->>F: lat, lng
    F->>F: sortByDistance(offers, origin)
    Note over F: the Point lives in one variable<br/>of OfferList.jsx and stays there
```

1. **The BFF sends store places, not person places.** Each offer carries its
   store's `location`, read from [`bff/config/stores.yaml`](../bff/config/stores.yaml)
   by [`places.py`](../bff/server/places.py). It is a public file, written by
   hand, the same for every visitor.
2. **The frontend asks for the origin.** `askLocation()` returns
   `{ lat, lng }` or `null`, and it is kept in `origin`, a React ref inside
   [`OfferList.jsx`](../frontend/src/components/OfferList.jsx).
3. **The frontend computes.** `sortByDistance` measures every store against
   the origin by Haversine and reorders the rows. Only the order that is seen
   changes; the quantity spread keeps reading offers by price.
4. **The screen says the result.** "A 52 km de ti" is the distance rounded,
   drawn and forgotten.

## Why the Server cannot Find Out

The guarantee does not rest on a promise; it rests on the shape of the Flow.

- **The request does not carry the point.** Requests leave through
  [`api.js`](../frontend/src/shared/api.js) with the body each screen hands it, and none
  hands it `origin`. The offers response is the same for any visitor.
- **Only `OfferList.jsx` and `nearby.js` touch the origin.** No other file in
  `frontend/src` or in the BFF calls `navigator.geolocation` or reads the variable.
- **Nothing is persisted.** The origin goes to neither `localStorage` nor
  `sessionStorage`. Reloading the page is asking again; the search history
  keeps an `id` and a label, never places.
- **The BFF has nowhere to put it.** `places.py` reads only stores. No route
  receives a point, so none could log one.

So MUCHI computes something intimate from a public fact: store places travel
toward the person, and the person's place stays where it was.

## What this Guarantee does not Cover

- **The IP address.** Every web request shows it, as at any site. MUCHI does
  not use it to locate anyone, but this document cannot say the server does
  not see it.
- **Third-party scripts.** When an account is set, the
  [AdSense](advertising.md) tag runs on the same page. The guarantee covers
  MUCHI's code, which hands the point to no one; it does not cover what a
  foreign script could ask the browser for on its own.
- **A remembered permission.** A person who chose "Always allow" does not see
  the question again. It is revoked in the browser settings, not in MUCHI.
- **Store precision.** A coordinate with `source: comuna` is the center of
  the Comuna, not the door. The kilometers are enough to sort and not to walk.
- **An automatic proof of "never leaves".** The tests cover the order, the
  denied permission and the store places
  ([`nearby.test.js`](../frontend/tests/nearby.test.js),
  [`test_web_api.py`](../bff/tests/test_web_api.py)). None asserts that the point
  does not travel; today that is checked by reading, with a `grep` for
  `origin` in `frontend/src`.

## If Someone Wants to Send it

The short answer is no. A feature that needs the point on the server, such as
filtering by radius before answering, changes the promise this page makes, and
changing it asks for three things together:

- Say it in the interface, before the browser's question.
- Rewrite this document in both languages.
- A test that fails if the point appears in a request.

Until then, sorting by proximity happens in the buyer's browser, and the
server only delivers the stores.
