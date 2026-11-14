# Colecciones de Bruno

Open `collections/Muchi API` in Bruno and select the `Local` environment.

Run `Create Search` before the search status, results, or cancel requests.
The request saves the returned search ID into the environment automatically.

The local environment expects the API at `http://127.0.0.1:8081` with the
development Bearer token from `compose.yaml`.

`Production` leaves the token empty on purpose: it is a secret variable, so
Bruno asks for it and never writes it to disk. The token lives in Secret
Manager and muchi-api rotates it.

The whole collection runs from a terminal:

```bash
npx @usebruno/cli run --env Local -r
```
