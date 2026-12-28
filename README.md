# shortlink-api

A small URL shortener API in Go, built with only the standard library and packaged for Docker and Kubernetes.

## Features

- Creates short codes and redirects to the original URL
- Separate liveness and readiness checks
- Graceful shutdown, so open requests finish before the server exits
- Small container image that runs as a non-root user

## Run it

With Go 1.27 or newer:

```bash
go run .
```

With Docker:

```bash
docker build -t shortlink-api:v1 .
docker run --rm -p 8080:8080 shortlink-api:v1
```

## API

| Request | Result |
|---|---|
| `POST /links` with `{"url":"https://go.dev"}` | 201 and a short code |
| `GET /{code}` | Redirects to the URL |
| `GET /healthz` | Liveness check |
| `GET /readyz` | Readiness check, 503 when not ready |

```bash
curl -X POST localhost:8080/links -d '{"url":"https://go.dev"}'
```

## Deploy to Kubernetes

Load the image into your local cluster first, because it isn't on a public registry.

```bash
kubectl apply -f k8s/app.yaml
```

## Limits

Links are kept in memory. They are lost on restart, and the Deployment runs one replica because copies wouldn't share them. The next step is Postgres.

## Development

```bash
go test ./...
```

## Read more

[I shrank a Go Docker image from 1.44 GB to 15.7 MB](https://shashwatx.dev/writing/shrink-go-docker-image.html)
