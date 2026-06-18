# AEM Edge Delivery Services Mock Backend

This repository provides a self-contained local backend for the Thai Airways AEM clone project. It serves REST endpoints matching the frontend's mock API contract and persists data using PostgreSQL via Prisma. 

## Features
- **Zero hardcoded credentials**: Fully configurable via environment variables.
- **Idempotent seeding**: Automatically seeds the database on startup.
- **Ngrok tunneling**: Exposes the backend for testing with real devices/AEM Edge Delivery via a public tunnel.

## Prerequisites
- Docker and Docker Compose
- (Optional) An Ngrok account if you wish to use a custom domain.

## Setup & Running

1. **Configure Environment:**
   Copy the example environment file and edit it to include your `NGROK_AUTHTOKEN`:
   ```bash
   cp .env.example .env
   ```

2. **Start the Services:**
   Run the following command to build the Go app and start all containers:
   ```bash
   docker-compose up --build
   ```
   This will start:
   - `db`: PostgreSQL on internal port 5432
   - `app`: Go application on port 8080 (by default)
   - `ngrok`: A tunnel forwarding to the app.

3. **Find the Public URL:**
   Once running, you can find the Ngrok public URL by visiting: `http://localhost:4040` or inspecting the console output of the ngrok container.

## API Endpoints
All endpoints are available at `/api/v1` and map directly to the frontend blocks:
- `GET /api/v1/airports`
- `GET /api/v1/trending`
- `GET /api/v1/offers`
- `GET /api/v1/lifestyle`

Healthcheck:
- `GET /healthz`

## Extending the API (Adding a 5th Resource)

To add a new resource, follow this exact scalable pattern:

1. **Update Schema**: Add the model in `prisma/schema.prisma` with an `@@map` attribute.
2. **Generate Client**: The docker build process will run `npx prisma generate`, or you can run it locally.
3. **Create Handler**: Add `internal/handlers/<resource>.go` following the pattern of existing handlers.
4. **Register Route**: Add the route in `internal/httpserver/router.go`.
5. **Update Seed Data**: Add the mock data arrays to `internal/seed/data.go` and update `internal/seed/seed.go` to insert the new resource on startup.
