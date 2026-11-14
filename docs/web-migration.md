# The Frontend and Its Boundary

**English** · [Español](web-migration.es.md)

MUCHI used to have only one possible interface: the frontend rendered,
decided and stored state in the same run. Changing a visual detail meant
repainting the entire page, and any other interface — an app, widget or bot —
would have had to implement the rules again.

Now there are two parts and a clear boundary:

```text
Browser ──► frontend/  (React 19 + Vite) renders, does not decide
                │  fetch /api/...
                ▼
           bff/server/  (FastAPI, the BFF) decides and keeps the Token
                │  Bearer + /v1
                ▼
        MUCHI API (Cloud Run)         searches and persists Searches
```

## Why a BFF Instead of Calling the API from the Browser

The API security token is a Bearer token. Carrying it in the browser would
publish it: anyone could open developer tools and copy it. The BFF keeps it
on the server and exposes only what the frontend needs.

The domain rules also stay in one place. Treatment, the MUCHI Dollar,
currency ordering, the cheapest offer and cart allocation live in
`bff/server/presenter.py` and reuse `bff/muchi/mtg/`, the same modules used by `app.py`.
The frontend receives presentation-ready JSON: badges with their text,
prices with their currency and the offer marked as cheapest.

## What the BFF Exposes

| Route | Purpose |
| --- | --- |
| `GET /api/config` | MUCHI Dollar, polling interval and limits. Never the token. |
| `GET /api/muchi` | The cat's phrases: greetings, petting, help and light. |
| `POST /api/decklist` | Parses the list without using a search. |
| `POST /api/searches` | Creates a search. Receives text and an idempotency key. |
| `GET /api/searches/{id}` | State and presented offers in one request. |
| `POST /api/searches/{id}/cancel` | Cancels the active search. |
| `GET /api/searches/{id}/cart?shipping=` | The cart in CLP, allocated by store. |
| `GET /api/sources` | Source status. |

Errors preserve the existing domain distinction: a `502` carries
`retriable: true`, and the frontend retries while retaining received data;
a `409` carries `retriable: false` and stops automatic polling, because that
search no longer exists.

The BFF stores no state. Every request asks the API, so a new Cloud Run
instance serves the same way as the previous one, and the `?search=<id>` link
continues working across sessions and machines.

## What the Frontend Does

`frontend/src/App.jsx` orchestrates: it loads configuration, polls every
`poll_seconds` while the search is pending and stops on a terminal state.
Search history and theme selection live in `localStorage`; previously they
lived in the server session and were lost when it closed.

The palette is the same one from `muchi/mtg/style.py`, now in
`frontend/src/shared/styles.css`. Dark mode changes CSS variable values without rewriting rules.

## Development

```bash
cp bff/.env.example bff/.env # fill in MUCHI_API_URL and MUCHI_API_TOKEN
./start-web.sh            # BFF on :8000, Frontend at http://127.0.0.1:5173
```

Vite forwards `/api` to the BFF, so the browser sees a single origin and no
CORS configuration is needed in development or production.

## Deployment on GCP

One Cloud Run service serves the compiled frontend and the BFF. The
`Dockerfile` builds `frontend` with node and copies `dist` into the Python image.

```bash
gcloud builds submit --config cloudbuild.yaml \
  --substitutions=_SERVICE=muchi-web,_REGION=southamerica-east1
```

The token is mounted from Secret Manager during deployment; it is not
written into the image or repository:

```bash
gcloud run services add-iam-policy-binding muchi-web --region=southamerica-east1 \
  --member=allUsers --role=roles/run.invoker
```

A bucket with a CDN could serve the frontend more cheaply, but the token
would still require a second service. A single Cloud Run service with
`min-instances=0` costs practically nothing while nobody visits, and avoids
both CORS and a second deployment to keep synchronized.

## The Previous Frontend

There were two before this one, and this section records both migrations.

The first is gone. `app.py`, its configuration, its dependency and the parts
that built HTML for it were removed when Vue replaced it. Its history lives
in the commits; its code is no longer in the current tree.

A Vue 3 frontend came next, and React 19 later replaced it in turn. The
decision was not technical: nearly everyone uses React, and the market leaves
little choice but to learn it one way or another. Since then the whole
frontend is React. The commits "Port the frontend to React as an experiment"
and "Replace the Vue frontend with React" keep that step.

The boundary did not move: both talked to the same BFF, and the
framework-free logic —search, stock, names— moved whole into
`frontend/src/shared/`.
