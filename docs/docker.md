# Docker

This guide helps you set up and run the app with Docker Compose.

## Configure your environment

All config lives in one `.env` file next to `docker-compose.yaml`. Copy `.env.example` to `.env` and edit it.
Compose reads it, and the app containers get all of it. Inside Docker, Compose sets only the container hosts and ports.

These are the values to set for a deployment:

| Variable | Default | Description |
|----------|---------|-------------|
| `WEB_CLIENT_DOMAIN` | `localhost` | Your domain. Email links use it. |
| `APP_ENVIRONMENT` | `local` | `production` when users reach the app over HTTPS, for example through a reverse proxy. Production cookies need HTTPS, so log in fails over plain HTTP. Otherwise `development`. |
| `DATABASE_USER` | `postgres` | Database user. |
| `DATABASE_PASSWORD` | `postgres` | Database password. |
| `DATABASE_NAME` | `go-web-template` | Database name. |
| `REDIS_PASSWORD` | empty | Redis password. Required in production. |
| `SEED_ROOT_USER` | `root@local.host` | Email of the first user. |
| `SEED_ROOT_PASSWORD` | empty | Password of the first user. Empty: the seed does not create the user. Production does not accept `password`. |
| `MAILER_HOST` | empty | SMTP server for email links. Empty writes the links to the API log. |
| `COMPOSE_PROFILES` | empty | `observability` also starts Prometheus, Loki, Alloy and Grafana. See [Observability](#observability). |
| `GRAFANA_PASSWORD` | `admin` | Grafana admin password. |
| `WEB_CLIENT_PORT` | `5173` | Host port of the app. |
| `GRAFANA_PORT` | `3000` | Host port of Grafana. |
| `WEB_CLIENT_BIND` | `127.0.0.1` | Host address of the app port. `127.0.0.1` keeps it on this machine. `0.0.0.0` opens it to your network. |
| `GRAFANA_BIND` | `127.0.0.1` | Host address of the Grafana port, like `WEB_CLIENT_BIND`. |
| `PROXY_NETWORK` | `go-web-template-proxy` | Network the client and Grafana join. See [Run behind a reverse proxy](#run-behind-a-reverse-proxy). |
| `PROXY_EXTERNAL` | `false` | `true` when `PROXY_NETWORK` is the existing network of your reverse proxy. |

> ⚠️ **Warning:** The defaults are not safe. Set your own passwords before you deploy publicly.

## Images

`docker-compose.yaml` pulls the published images, `nootey/go-web-template` and `nootey/go-web-template-client`.
Each release builds them for amd64 and arm64, so the same file runs on a server and on an ARM board.
`docker-compose.build.yaml` builds them from source instead.

The `up`, `migrate` and `seed` make commands pull the latest published images, so `make docker-up` also updates the app.
The observability images use fixed versions, so a pull does not update them.
To update one, change its tag in `docker-compose.yaml`.
To build from source instead, add `build=1`, for example `make docker-up build=1`.

## Migrations

The `migrate` service runs `migrate up` before the API starts.
Each start applies new migrations, so the first start also creates the schema.

## Log folder

The API runs as a user with the fixed id `1000`, not as root. It writes its log to the `logs/` folder on the host, so that user must own the folder.
On a Linux host, run this in the folder of `docker-compose.yaml` before the first start:

```sh
mkdir -p logs
sudo chown -R 1000:1000 logs
```

Do the same once when you upgrade from a version that ran as root, before you start the new version. Its log files belong to root, and the API does not start if it cannot write to them.
Docker Desktop on macOS and Windows does not need this step.

## Run the stack

`docker-compose.yaml` holds the app and the observability stack (Prometheus, Loki, Alloy and Grafana).
The observability stack is off by default. To start the services, use:

```sh
make docker-up
```

Before the first start, do the step in [Log folder](#log-folder).
For the first time setup, set `SEED_ROOT_PASSWORD` in `.env`, then seed the root user after the first start:

```sh
make docker-seed
```

The app is then available at `http://localhost:<WEB_CLIENT_PORT>`. With observability on, Grafana is at `http://localhost:<GRAFANA_PORT>`.
Both ports listen on `127.0.0.1` only. To reach them from other devices, set `WEB_CLIENT_BIND` and `GRAFANA_BIND` to `0.0.0.0`.
The traffic is then plain HTTP, so keep `APP_ENVIRONMENT=development`.

To restart or stop all services, use:

```sh
make docker-restart
make docker-down
```

## Observability

To turn on Prometheus, Loki, Alloy and Grafana, set this in `.env` and start the stack again:

```sh
COMPOSE_PROFILES=observability
```

To turn them off, empty the value. Compose does not stop services that already run, so stop them once:

```sh
make observability-down
```

Their data stays in the volumes.

## Run behind a reverse proxy

For a host that already runs a reverse proxy, such as Caddy, on a Docker network. The proxy serves HTTPS.

Set these values in `.env`. The network must already exist.

```sh
PROXY_NETWORK=<network of your proxy>
PROXY_EXTERNAL=true
APP_ENVIRONMENT=production
```

The client and Grafana join that network, and the proxy reaches them by container name:

- the app: `go-web-template-client-1:80`
- Grafana: `go-web-template-grafana-1:3000`

The database, Redis and the API stay on the stack's private network. The host ports stay on `127.0.0.1`, so other devices come in only through the proxy.
Start the stack with `make docker-up`, as above.

## Deploy without the source code

A host that only runs the published images needs these files from the repository, in one folder:

- `docker-compose.yaml`
- `.env`
- `config/docker/` (Loki, Alloy, Grafana and the Prometheus rules), only with observability on
- an empty `logs/` folder that user `1000` owns. See [Log folder](#log-folder).

When you update from a version that ran as root, first change the owner of `logs/`, as in [Log folder](#log-folder).

Start or update the stack from that folder:

```sh
docker compose pull
docker compose up -d
```

The `name:` line in `docker-compose.yaml` sets the project name, and the project name prefixes the volumes. A new name starts with empty volumes.

## Local development

`make run` runs the API on your host. With `COMPOSE_PROFILES=observability` in `.env`, it first starts the observability services from `docker-compose.yaml`.
Prometheus then scrapes the API at `host.docker.internal:<SERVER_PORT>`, not at the `api` container.

To start or stop only the observability services, whatever `.env` says, use:

```sh
make observability-up
make observability-down
```
