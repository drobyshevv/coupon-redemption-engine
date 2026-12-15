# Coupon Redemption Engine

A REST API service for creating discount campaigns and processing coupon redemptions.

The service manages campaign limits and user redemption limits while ensuring data consistency during concurrent requests.

## Features

- Campaign creation and retrieval.
- Coupon redemption and cancellation.
- Global redemption limits per campaign.
- Redemption limits per user.
- Transactional operations.
- Concurrent request handling.

## Built With

- **Go** — application backend
- **PostgreSQL** — data storage
- **pgx** — PostgreSQL driver
- **Chi** — HTTP router
- **Goose** — database migrations
- **Docker** — containerization

## Getting Started

### Prerequisites

- Go
- Docker
- Docker Compose

### Run the application

Clone the repository:

```bash
git clone https://github.com/drobyshevv/coupon-redemption-engine.git
cd coupon-redemption-engine
```

Start the application:

```bash
docker compose up --build
```

## Project Structure

```text
cmd/
  server/              Application entry point

internal/
  adapter/
    postgres/          PostgreSQL adapters
  app/                 Application initialization
  config/              Configuration
  controller/          HTTP handlers and routing
  domain/              Domain models
  errors/              Application errors

migrations/            Database migrations
```

## License

MIT