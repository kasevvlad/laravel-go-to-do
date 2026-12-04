# Laravel Go To-Do

A small to-do app built with [Laravel for Go](https://laravel.com/go), Inertia, React, TypeScript and Tailwind. Data lives in SQLite.

Features: add a task, mark it done, rename it, delete it. Open tasks come first.

## Requirements

- Go 1.27+
- Node.js 22+
- [Laravel CLI](https://laravel.com/go/docs/installation) (optional, `go run .` works too)

## Getting started

```sh
cp .env.example .env
go run . key:generate
npm install
go run . migrate
laravel dev
```

Open http://127.0.0.1:8000.

## Tests

```sh
go test ./...
npm run types:check
npm run check
```

## Layout

- `handlers/todos` — index, store, update, destroy
- `models/todo.go` — the `Todo` model
- `database/migrations` — schema, including the `todos` table
- `database/factories/todo.go` — factory for tests
- `resources/js/pages/Todos/Index.tsx` — the page
- `tests/feature/todos_test.go` — feature tests
