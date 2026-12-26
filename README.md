<div align="center">

# Go Web Template

**Start your web app with the login, the client and the deploy already done.**

[Quick start](#quick-start) · [Features](#features) · [Make it yours](#make-it-yours) · [Local development](#local-development) · [Docker guide](docs/docker.md)

</div>

## Features

- **Login that is ready to use.** Sign up, email confirmation, password reset and "remember me" sessions work from the start.
- **A client with the auth pages done.** Vue 3, TypeScript, PrimeVue and Tailwind CSS.
- **SQL you can read.** Write plain SQL for PostgreSQL, and sqlc turns it into typed Go code.
- **Tests on a real database.** Unit tests use mocks, and integration tests start their own PostgreSQL.
- **Ready for Docker.** Docker Compose runs the app, the database and Redis, also behind a reverse proxy.
- **See what the app does.** Turn on Prometheus, Loki, Alloy and Grafana with one setting.
- **Releases from a label.** Merge a labelled PR, and GitHub Actions tags the version and pushes the images.

## Quick start

Try the template as it is. You need Docker and make.

```sh
git clone https://github.com/nootey/go-web-template.git myapp
cd myapp
cp .env.example .env         # set your own SEED_ROOT_PASSWORD
mkdir -p logs                # so that Docker does not create it as root
make docker-up build=1
make docker-seed build=1     # first start only: creates the root user
```

Open http://localhost:5173 and log in with `SEED_ROOT_USER` and `SEED_ROOT_PASSWORD` from `.env`.

See the [Docker guide](docs/docker.md) for all settings, updates and a reverse proxy.

## Make it yours

If the quick start still runs, stop it first with `make docker-down`.

Replace `go-web-template` with your app name in the Go module, the imports and the config files:

```sh
grep -rlI 'go-web-template' --exclude-dir=.git --exclude-dir=node_modules . | xargs sed -i 's/go-web-template/myapp/g'
```

This also renames the Docker images in `docker-compose.yaml` and `.github/workflows/build-image.yml`.
Check that the image names point to your Docker Hub account.
The client shows the name `MyApp` in `client/index.html`, `client/src/pkg/router/router.ts` and
`client/src/pkg/components/AuthSkeleton.vue`.

## Local development

### Requirements

- Go 1.27.5+
- Node 22.18+ or 24.11+, and pnpm
- PostgreSQL
- Redis 7+
- Docker, for the integration tests and the optional observability stack (`COMPOSE_PROFILES=observability` in `.env`)

### Configure

Create the configuration files from their examples and edit them:

- `./.env.example` -> `./.env`
- `./client/.env.example` -> `./client/.env` (optional, defaults work for local dev)

In `./.env`, set the `DATABASE_*` and `REDIS_*` values of your servers, and your own `SEED_ROOT_PASSWORD`.
Create an empty database with the name in `DATABASE_NAME`.

### Run

Run the migrations and seeders, then start the server:

```sh
make migrate-up
make seed
make run
```

Start the client in a second terminal:

```sh
cd client && pnpm install && pnpm run dev
```

By default, the app is available at http://localhost:3030, and the API health check at http://localhost:8080/health.
Log in with the root user from `.env` (`SEED_ROOT_USER` and `SEED_ROOT_PASSWORD`).
Sign up is off by default. Set `APP_ALLOW_SIGNUP=true` to turn it on.

## Documentation

- [Development](docs/development.md): database, adding a resource, config, tests, linting and releases
- [Docker](docs/docker.md): setup, observability, reverse proxy and deploys

## License

[MIT](LICENSE)
