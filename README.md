# Pigment

A colour palette generator built with Laravel Go, Inertia and React.

Press **Space** or click **Shuffle** for a new palette. Lock colours to keep them, click a swatch to copy its hex value, or download the five colours as CSS custom properties. The URL encodes all five choices.

## Run locally

Use Go 1.27+ and Node.js 22.18+ with npm. No database or queue worker is required.

```sh
cp .env.example .env
npm ci
npm run build
go run . key:generate
go run .
```

Open [localhost:8000](http://127.0.0.1:8000). The health endpoint is `/up`.

## Laravel Cloud

Choose the [Laravel Go runtime](https://laravel.com/go/docs/deployment#deploying-to-laravel-cloud). Include `npm ci && npm run build` in the build commands alongside `go build -o app .`. Leave deploy commands empty. Cloud provides the application key and listening port.

## Checks

```sh
npm run types:check
go test ./...
go vet ./...
```
