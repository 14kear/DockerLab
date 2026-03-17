### 0. Что это за проект

REST API сервис аутентификации на Go.
Запускается в Docker через три контейнера:

- `auth-service` - приложение
- `db-auth` - PostgreSQL
- `redis-auth` - Redis

Снаружи доступен только API на `localhost:8080`.

### 1. Dockerfile приложения

В проекте уже есть `auth/Dockerfile`.

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/auth-service ./auth/cmd

FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /out/auth-service /app/main

EXPOSE 8080
CMD ["/app/main"]
```

Что здесь важно:

- `FROM` - сначала берем образ для сборки Go-приложения, потом легковесный runtime образ
- `WORKDIR` - рабочая директория внутри контейнера
- `COPY` - копируем зависимости и исходники
- `RUN` - скачиваем зависимости и собираем бинарник внутри Docker
- multi-stage сборка уже есть
- `CMD` - команда запуска контейнера

### 2. Файл docker-compose.yml

В корне проекта уже есть `docker-compose.yml`.

Что важно для нашего проекта:

1. В `POSTGRES_HOST` должен быть не `localhost`, а имя сервиса базы: `jwt-auth-db`
2. В `REDIS_ADDR` должен быть не `localhost`, а имя сервиса Redis: `jwt-auth-redis:6379`
3. Наружу публикуем только API:
   `8080:8080`
4. PostgreSQL не пробрасываем наружу
5. Для PostgreSQL есть volume:
   `postgres_data:/var/lib/postgresql/data`
6. Все контейнеры находятся в одной bridge-сети

### 3. Файл .env

Локально в корне проекта нужен `.env`.
Он не пушится в git, потому что добавлен в `.gitignore`.

Текущий набор переменных:

```env
APP_ENV=local
ACCESS_TTL=15m
REFRESH_TTL=168h
HTTP_PORT=:8080
AUTH_SECRET=local-dev-secret
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=
SMTP_PASSWORD=
SMTP_FROM=
POSTGRES_HOST=jwt-auth-db
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=123456
POSTGRES_DB=jwt_db
POSTGRES_SSLMODE=disable
REDIS_ADDR=jwt-auth-redis:6379
```

Что откуда берется:

- сначала читается `auth/config/local.yaml`
- потом значения из `.env` переопределяют конфиг

### 4. Запуск проекта

Сборка:

```powershell
docker compose build
```

Запуск:

```powershell
docker compose up -d
```

Проверка контейнеров:

```powershell
docker compose ps
```

Остановка:

```powershell
docker compose down
```

### 5. Что можно проверять в Postman

Базовый адрес:

```text
http://localhost:8080
```

Маршруты:

- `POST /auth/register`
- `POST /auth/verification`
- `POST /auth/login`
- `GET /auth/me`
- `GET /auth/tokens`
- `POST /auth/refresh`
- `POST /auth/logout`

### 6. Что сделано по требованиям лабы

- организована Docker-сеть в `docker-compose.yml`
- контейнер приложения собирается из исходников на любом окружении
- Dockerfile разбит на stages
- снаружи доступен только API
- у PostgreSQL нет port-forwarding
- у PostgreSQL есть volume
- в Dockerfile и docker-compose нет паролей и токенов
- приложение получает секреты из переменных окружения
- `.gitignore` настроен

### 7. Что надо понимать на защите

- `port-forwarding` - проброс порта контейнера на хост
- `volume` - отдельное хранилище Docker для данных контейнера
- `RUN` - выполняется на этапе сборки образа
- `CMD` - команда по умолчанию при запуске контейнера
- `ENTRYPOINT` - фиксированная точка входа контейнера
- `context` - набор файлов, доступных Docker при сборке
- `bridge` - стандартная docker-сеть для связи контейнеров
- `image` - шаблон контейнера
- `container` - запущенный экземпляр образа
