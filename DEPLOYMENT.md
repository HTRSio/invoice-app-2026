# Deployment

How to run the app as a public demo on a Linux server, behind nginx on the same machine. The examples use `/srv/invoice-app` and `invoice.example.com`.

## Build

Build on your own machine. SQLite is built in, so the server needs neither Go nor Node.js, nor a database server.

```sh
npm ci
npm run build
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o invoice-app .
```

Use `GOARCH=arm64` for an ARM server.

Leave out `public/hot` when you upload `public/`. The development server creates it, and with that file, the pages would load their assets from your own machine.

## Files on the server

```text
/srv/invoice-app/
├── invoice-app        the program, replaced by each update
├── public/            the assets, replaced by each update
├── .env               the settings, readable only by the app's user
└── storage/
    └── database.sqlite
```

Updates must never touch `.env` and `storage/`. SQLite also writes `database.sqlite-wal` and `database.sqlite-shm` next to the database, so the app's user needs write access to the whole directory. Neither `storage/` nor `.env` may be inside a directory that nginx serves.

## Settings

```ini
APP_NAME="Invoice App"
APP_ENV=production
APP_DEBUG=false
APP_KEY=
APP_URL=https://invoice.example.com

SERVER_HOST=127.0.0.1
SERVER_PORT=8000

DATABASE_URL=sqlite:///srv/invoice-app/storage/database.sqlite

SESSION_DRIVER=database
SESSION_LIFETIME=1440
SESSION_SECURE_COOKIE=true

CACHE_STORE=database
LOG_LEVEL=info
```

Run `./invoice-app key:generate --show` once on the server and paste the result into `APP_KEY`. Never reuse the key from your own machine, and never commit it.

- `APP_URL` also decides which host the app answers. Any other host gets a `400`.
- `SERVER_HOST=127.0.0.1` makes the app reachable only through nginx.
- `SESSION_LIFETIME` is how long a visitor's data is kept after their last visit, in minutes.
- `CACHE_STORE=database` keeps the rate limits across restarts.

## Database

Run this before the first start and before each update goes live:

```sh
./invoice-app migrate --force
```

## Keep it running

`/etc/systemd/system/invoice-app.service`:

```ini
[Unit]
Description=Invoice App
After=network.target

[Service]
User=invoice-app
WorkingDirectory=/srv/invoice-app
ExecStart=/srv/invoice-app/invoice-app
Restart=always
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
```

```sh
systemctl enable --now invoice-app
```

## Nightly cleanup

Without this cron entry for the app's user, visitors' data is never deleted:

```cron
* * * * * cd /srv/invoice-app && ./invoice-app schedule:run >> /dev/null 2>&1
```

`./invoice-app schedule:list` should show `prune-visitors`, `prune-sessions`, and `cache:prune` at 03:00 UTC.

## nginx

```nginx
location / {
    proxy_pass http://127.0.0.1:8000;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

The app believes `X-Forwarded-For` and `X-Forwarded-Proto` only from the same machine. If another proxy or a CDN sits in front of nginx, add its networks to `TrustedProxies` in `bootstrap/app.go`. Otherwise all visitors share one rate limit.

## Updates

1. Build, and upload the new `public/` and the new program under a temporary name, such as `invoice-app.new`.
2. Run `./invoice-app.new migrate --force`.
3. Run `mv invoice-app.new invoice-app && systemctl restart invoice-app`.

On restart, the app finishes the requests in progress first, for up to 20 seconds.

## Check

```sh
curl -sI https://invoice.example.com/invoices
```

- The status is `200`.
- `X-Robots-Tag` is `noindex`.
- Both `Set-Cookie` lines contain `Secure`. The session cookie also contains `HttpOnly`.
- `https://invoice.example.com/up` answers `200`. Use it for monitoring, because every request to `/invoices` without a cookie creates a visitor.

## Laravel Cloud instead

[Laravel Cloud](https://laravel.com/go/docs/deployment#deploying-to-laravel-cloud) handles the proxy, HTTPS, and the process. The SQLite file is the catch: many hosts erase `storage/` on every deploy, so use one of Cloud's managed databases. That needs its driver next to `sqlite.Driver` in `bootstrap/app.go`, and a test run against that database. Also turn on the scheduler for the nightly cleanup.
