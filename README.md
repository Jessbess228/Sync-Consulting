# Sync Consulting (website builder + CMS)

Vite Puck app at `/website-builder/` and CMS API at `/cms-api/*` (Go `syncserver`).

## Local development

```bash
npm install
npm run build
PORT=5556 APP_ROOT=. STATIC_ROOT=./dist go run ./cmd/syncserver
```

In another terminal:

```bash
npm run dev
```

Vite is on `:5174` and proxies `/cms-api` to `:5556`.

## Production

`Dockerfile` builds the Vite app and `syncserver` (one process on `PORT`).

Deploy to Cloud Run; set `SYNC_APP_ORIGIN` on the portfolio Website service to this URL.

Env (see `.env.example`): `CMS_PASSWORD`, `LAYOUT_PATH`, SMTP vars for bookings.
