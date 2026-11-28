# Docker

This guide helps you set up and run the app with Docker Compose.

## Configure your environment

All config lives in one `.env` file next to `docker-compose.yaml`. Copy `.env.example` to `.env` and edit it.
Compose reads it, and the app containers get all of it. Inside Docker, Compose sets only the container hosts and ports.

These are the values to set for a deployment:

| Variable | Default | Description |
|----------|---------|-------------|
| `WEB_CLIENT_DOMAIN` | `localhost` | Your domain. Traefik routes it, and email links use it. |
| `APP_ENVIRONMENT` | `local` | `production` on a server with Traefik. `development` on an ARM board, which has no HTTPS. |
| `TRAEFIK_EMAIL` | `support@example.com` | Email for Let's Encrypt. |
| `DATABASE_USER` | `postgres` | Database user. |
| `DATABASE_PASSWORD` | `postgres` | Database password. |
| `DATABASE_NAME` | `go-web-template` | Database name. |
| `REDIS_PASSWORD` | empty | Redis password. Required in production. |
| `SEED_ROOT_USER` | `root@local.host` | Email of the first user. |
| `SEED_ROOT_PASSWORD` | `password` | Password of the first user. |
| `MAILER_HOST` | empty | SMTP server for email links. Empty writes the links to the API log. |
| `GRAFANA_PASSWORD` | `admin` | Grafana admin password. |
| `WEB_CLIENT_PORT` | `5173` | ARM only: the host port of the app. |
| `GRAFANA_PORT` | `3000` | ARM only: the host port of Grafana. |

> ⚠️ **Warning:** The defaults are not safe. Set your own passwords before you deploy publicly.

## Images

`docker-compose.yaml` pulls the published images, `nootey/go-web-template` and `nootey/go-web-template-client`.
Each release builds them for amd64 and arm64. `docker-compose.build.yaml` builds them from source instead.

The `up`, `migrate` and `seed` make commands pull the latest published images, so `make docker-up` also updates the app.
To build from source instead, add `build=1`, for example `make docker-up build=1`.

## Migrations

The `migrate` service runs `migrate up` before the API starts.
Each start applies new migrations, so the first start also creates the schema.

## Run on a server

Traefik gets a TLS certificate from Let's Encrypt, so your domain must point to the server, and ports 80 and 443 must be open.

To start all services, including the observability stack, use:

```sh
make docker-up
```

For the first time setup, seed the root user after the first start:

```sh
make docker-seed
```

The app is then available at `https://<your-domain>`.
Grafana is available at `https://grafana.<your-domain>`.

To restart or stop all services, use:

```sh
make docker-restart
make docker-down
```

## Run on an ARM board

For a Raspberry Pi or another ARM board. The board runs no Traefik.
The client serves the app on `WEB_CLIENT_PORT`, and Grafana runs on `GRAFANA_PORT`.
Set `APP_ENVIRONMENT=development`: production needs HTTPS for its cookies.

Use the same make commands as on a server, and add `arm=1`:

```sh
make docker-up arm=1
make docker-seed arm=1   # first time setup only
```

The app is then available at `http://<WEB_CLIENT_DOMAIN>:<WEB_CLIENT_PORT>`.

To restart or stop all services, use:

```sh
make docker-restart arm=1
make docker-down arm=1
```

## Run behind your own reverse proxy

For a host that already runs a reverse proxy, such as Caddy, on a Docker network. The app then publishes no host ports and runs no Traefik.
The client and Grafana join the network set in `PROXY_NETWORK`, and the proxy reaches them by container name.

Set `PROXY_NETWORK` in `.env` to the name of the proxy's network. The network must already exist.
A value there turns on proxy mode for the up, down and restart commands, with or without `arm=1`:

```sh
make docker-up arm=1
```

`proxy=1` also turns it on. To turn it off, clear `PROXY_NETWORK` in `.env`.

Point the proxy at `<project>-client-1:80` for the app and `<project>-grafana-1:3000` for Grafana.
