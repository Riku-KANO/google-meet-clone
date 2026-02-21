# Google Meet Clone

A full-stack clone of a video meeting app, built with a SvelteKit frontend and a Go API backend.

## Project Structure

- `clients/web`: SvelteKit frontend
- `servers/api`: Go API server
- `infra`: infrastructure-related files
- `docs`: project documentation

## Requirements

- Node.js (use `pnpm` for the web client)
- Go (for the API server)
- Docker (for local Postgres)

## Quick Start

1. Install dependencies for the web client.

```sh
cd clients/web
pnpm install
```

2. Start Postgres.

```sh
make db-up
```

3. Run migrations.

```sh
make migrate-up
```

4. Start the API server.

```sh
make run-api
```

5. Start the web app.

```sh
cd clients/web
pnpm run dev
```

The app runs at `http://localhost:5173` by default.

## Tests

### Web

```sh
cd clients/web
pnpm run lint
pnpm run test:unit
pnpm run test:e2e
```

### API

```sh
make test-api
```

## Notes

- `docker-compose.yml` configures the local Postgres instance used by the API.
- Update environment settings as needed for your local machine.
