# Backend Auth Project

Standalone backend project for the Docker lab, based on the authentication and registration service.

## Stack

- `auth-service` on Go + Gin
- `db-auth` on PostgreSQL 15
- `redis-auth` on Redis 7
- bridge network `backend-network`
- persistent volume `postgres_data`

Only the API is published outside Docker on `localhost:8080`. PostgreSQL and Redis stay inside the Docker network.

## Quick Start

1. Create a local `.env` file with:

```env
AUTH_SECRET=change-me
POSTGRES_HOST=jwt-auth-db
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=123456
POSTGRES_DB=jwt_db
POSTGRES_SSLMODE=disable
REDIS_ADDR=jwt-auth-redis:6379
```

2. Start the stack:

```powershell
docker compose up -d
```

SMTP is optional for local verification. If SMTP is not configured, the service logs the verification code instead of sending email.

## Routes

- `POST /auth/register`
- `POST /auth/verification`
- `POST /auth/login`
- `GET /auth/me`
- `GET /auth/tokens`
- `POST /auth/refresh`
- `POST /auth/logout`

## Docker Lab Checklist

Already covered:

- dedicated backend project with its own `go.mod`
- app, PostgreSQL and Redis run in separate containers
- containers are connected through a dedicated Docker bridge network
- database is not port-forwarded to the host
- PostgreSQL data is stored in a volume
- app image is built with a multi-stage Dockerfile
- `.env` is excluded from git

Still missing for full submission:

- Swagger/OpenAPI documentation
- webhook notification on refresh from a new IP
- logout does not invalidate an already issued access token before it expires
- `GET /auth/tokens` currently expects a JSON body, which is not a good HTTP shape
