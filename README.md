# ToDo API Service

A robust and production-ready RESTful API for managing tasks, built with Go. This project demonstrates clean architecture principles, containerization, and structured logging.

## Tech Stack
- **Language:** Go 1.26
- **Router:** [go-chi/chi](https://github.com/go-chi/chi)
- **Database:** PostgreSQL 16
- **Containerization:** Docker & Docker Compose
- **Migrations:** [golang-migrate](https://github.com/golang-migrate/migrate)
- **Logging:** Structured logging (slog) with custom middleware

## Features
- **CRUD Operations:** Create, Read, Update, and Delete tasks.
- **Graceful Shutdown:** Ensures database connections are closed properly on exit.
- **Environment Configuration:** Uses `.env` and YAML files via `cleanenv`.
- **Structured Logging:** Context-aware logs with `request_id` tracing.
- **Multi-stage Docker Build:** Minimal and secure final image based on Alpine Linux.

## Getting Started

### Prerequisites
- Docker and Docker Compose installed on your machine.

### Run the Application
To spin up the database, run migrations, and start the API in one command:

```bash
docker-compose up --build
```

The server will be available at: `http://localhost:8080`

## API Reference
| Method   | Endpoint      | Description                                    |
| :------- | :------------ | :--------------------------------------------- |
| `POST`   | `/tasks`      | Create a new task. Body: `{"title": "string"}` |
| `GET`    | `/tasks`      | List all tasks                                 |
| `PATCH`  | `/tasks/{id}` | Mark a task as completed                       |
| `DELETE` | `/tasks/{id}` | Delete a task by ID                            |
