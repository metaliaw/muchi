# Advertising, End to End

**English** · [Español](advertising.es.md)

MUCHI displays Google AdSense ads among offers. This document explains
what is required, in what order, which parts are automated and which parts
Google decides by reviewing the site.

## The Three Identifiers

They are often confused, and confusion costs days.

| Identifier | Example | Purpose |
| --- | --- | --- |
| Publisher ID (client) | `ca-pub-6368656861543000` | Identifies the account. One permanent ID. |
| Ad unit ID (slot) | `1234567890` | Identifies a space. One for each placement. |
| Customer ID | `3286538783` | Billing and support. Not used in MUCHI. |

None is a secret. The publisher ID travels with every page, and `ads.txt`
declares it publicly. They therefore use environment variables rather than
Secret Manager, which holds only `MUCHI_API_TOKEN`.

## The Flow

Four steps; only the last is entirely yours.

```text
1. Account       create the Account and register the Domain  -> interface
2. Review        Google visits and approves the Site         -> wait
3. Ad unit       create the unit; Google assigns the Slot    -> interface
4. Deployment    MUCHI_ADSENSE_SLOT=<slot> ./deploy.sh        -> yours
```

The AdSense API is used for reading. `sites` and `adunits` provide `list`
and `get`; `adunits.create` exists but is reserved for *AdSense for platforms*
publishers and rejects ordinary accounts. No script skips steps 1 and 3;
pretending otherwise only hides the wait.

The other half, which determines step 2, can be automated.

## What the Review Checks

Google visits the registered domain, rather than hosting's `.web.app`
address, and checks four things. Each can fail silently and cost another
review round.

- The homepage responds with 200 over HTTPS. Review cannot approve a site
  it cannot enter.
- `ads.txt` at the domain root declares the publisher. The BFF serves it in
  [`bff/server/main.py`](../bff/server/main.py); the domain must route there.
- The `google-adsense-account` tag appears in `<head>`, in
  [`frontend/index.html`](../frontend/index.html).
- The `adsbygoogle.js` loader points to the same publisher in that file.

The identifier appears in three places that do not read one another:
the compiled `<head>`, the BFF's `/ads.txt` and the frontend's `/api/config`.
If they diverge, MUCHI requests ads for one publisher while declaring
another. It produces no error; approval simply does not arrive, and you
learn about it days later.

## The Scripts

```bash
./setup-ads.sh    # full onboarding: prepares, checks and reports what is missing
./check-ads.sh    # status only; repeat while waiting
```

`setup-ads.sh` enables `adsense.googleapis.com`, obtains the ADC scope —
asking first, because it rewrites the machine's default credentials —
and asks AdSense which domain you registered, then verifies that domain.
It checks the four requirements, compares the three identifiers, reads
account alerts and reports what is missing and who owns the next action.
It is idempotent: rerunning changes nothing already correct.

On Windows, `setup-ads.cmd` and `check-ads.cmd` do the same.

### Two API Frictions

Neither diagnoses itself; both are already handled by the scripts.

The scope. Default ADC does not include AdSense. Without it, a `403`
mentions scopes without explaining the fix:

```bash
gcloud auth application-default login \
  --scopes=https://www.googleapis.com/auth/adsense,https://www.googleapis.com/auth/cloud-platform
```

The quota project. AdSense is not Cloud, but its API is charged to a Cloud
Project. Without the header, the request is attributed to gcloud's generic
project, and the `403` blames a project that is not yours:

```text
-H "x-goog-user-project: YOUR-PROJECT"
```

## States and Their Meaning

`setup-ads.sh` and `check-ads.sh` display the account, client and site `state`.
Progress happens one step at a time:

- `GETTING_READY`: Google is reviewing. Wait; it usually takes days.
- `READY`: unlocks the next step. Once client and site are both `READY`,
  the interface allows creating an ad unit.
- `Bloques: ninguno` (no ad units): there is no slot to deploy yet.

A policy block does not appear in `state`; it lives in alerts, which the
scripts read separately. Ignoring them makes a fixable problem look like
routine waiting.

## Creating the Ad Unit

Once the site is `READY`, choose:

**Ads → by ad unit → display → responsive.**

Google's code contains `data-ad-slot="1234567890"`. Those ten digits are
the value. Do not copy the `<script>` or `<ins>`: those are built by
[`GoogleAd.jsx`](../frontend/src/components/GoogleAd.jsx).

The same number is available through the API as the unit's
`reportingDimensionId`. `check-ads.sh` prints it and ends with a ready-to-copy command.

## How the Frontend Chooses What to Render

Three conditions live in [`App.jsx`](../frontend/src/App.jsx) and
[`AdSpot.jsx`](../frontend/src/components/AdSpot.jsx):

1. `environment === 'production'`. Outside production, the same algorithm
   chooses a placement but renders a placeholder, letting you test the
   selection without affecting Google's metrics.
2. Client and slot are present. If either is missing, MUCHI falls back to
   an internal promotion instead of requesting an unavailable ad.
3. Allocation. With a sponsor configured, one in four searches shows the
   sponsor and three show AdSense. Selection depends on the search ID's
   hash and stays stable across polls of the same search.

If Google's script fails to load because of an ad blocker or network
failure, `GoogleAd.jsx` leaves no hole: it says MUCHI is still looking for offers.

## The Variables

All are supplied as environment variables, empty by default. Unexported
settings are omitted by the frontend.

| Variable | Behavior when missing |
| --- | --- |
| `MUCHI_ADSENSE_CLIENT` | Falls back to the fixed publisher in `bff/server/main.py`. |
| `MUCHI_ADSENSE_SLOT` | Ads stay off; the internal promotion appears. |
| `MUCHI_SPONSOR_NAME` / `_TEXT` / `_URL` | No sponsor: AdSense gets all four searches. |

```bash
MUCHI_ADSENSE_SLOT=1234567890 ./deploy.sh
```

Export a whole `.env` with `set -a; . ./.env; set +a` before invoking it.

`deploy.sh` warns before uploading anything, and never stops deployment:

```text
~nya?~ Este Deploy va sin Anuncios: MUCHI_ADSENSE_SLOT esta vacio
       ./check-ads.sh dice si Google ya Asigno un Bloque
```

This says the deployment has no ads because the slot is empty and points
to `check-ads.sh` to see whether Google has assigned one. It is deliberately
a notice: while Google reviews the account, no slot exists. Blocking
deployment would leave MUCHI unpublished over something outside our control.

## When Something Goes Wrong

| Symptom | Likely cause |
| --- | --- |
| `403` with `ACCESS_TOKEN_SCOPE_INSUFFICIENT` | ADC lacks the scope. |
| `403` naming someone else's project | Missing `x-goog-user-project`. |
| `403 The caller does not have permission` | The publisher ID is not yours. |
| `404` for `ads.txt` | The BFF serves it only with a `ca-pub-` client. |
| Site stays `GETTING_READY` for weeks | Check alerts and the four review requirements. |
| Slot exists but no ad appears | Service is not `production`, or the slot never reached deployment; inspect `/api/config`. |
| Slot and `production` are set, but the space is empty | Normal during a new unit's first hours, and with an ad blocker enabled. |
