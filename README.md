# Backend Demo

A minimal Go REST API exposing `/health`, `GET /todos`, and `POST /todos` using only the standard library.

## Prerequisites
- Go 1.21+

## Configuration
Update `configs/config.yaml` to set the listening address:

```
address: :8080
```

## Run
```
make run
```

## Test
```
make test
```

## API
- `GET /health` — Liveness probe returning `{ "status": "ok" }`.
- `GET /todos` — Lists all in-memory todos.
- `POST /todos` — Accepts `{ "title": "your task" }` and returns the created todo.
