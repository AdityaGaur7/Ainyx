# GoTask - User Management Service

A high-performance RESTful API for managing users, built with Go, Fiber, and PostgreSQL.

## 🚀 Tech Stack

- **Language**: [Go](https://go.dev/)
- **Framework**: [Fiber v2](https://gofiber.io/)
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **SQL Generation**: [sqlc](https://sqlc.dev/)
- **Driver**: [pgx](https://github.com/jackc/pgx) / [lib/pq](https://github.com/lib/pq)

## 🛠️ Prerequisites

- Go 1.21 or higher
- PostgreSQL installed and running

## ⚙️ Setup & Installation

1.  **Clone the repository**
    ```bash
    git clone <repository-url>
    cd gotask
    ```

2.  **Database Setup**
    Ensure you have a PostgreSQL database running. By default, the application connects to:
    - **Host**: localhost
    - **Port**: 5432
    - **User**: postgres
    - **Password**: postgres
    - **Database**: postgres

    *Note: You can modify the connection string in `cmd/server/main.go`.*

3.  **Install Dependencies**
    ```bash
    go mod tidy
    ```

## ▶️ Running the Application

The application includes auto-migration logic that runs on startup.

```bash
go run cmd/server/main.go
```

The server will start on `http://0.0.0.0:8080`.

## 📡 API Endpoints

### Users

| Method | Endpoint     | Description          | Request Body |
| :----- | :----------- | :------------------- | :----------- |
| `POST` | `/users/`    | Create a new user    | `{"name": "John", "dob": "1990-01-01"}` |
| `GET`  | `/users/`    | List all users       | N/A |
| `GET`  | `/users/:id` | Get user by ID       | N/A |
| `PUT`  | `/users/:id` | Update user details  | `{"name": "Jane", "dob": "1990-01-01"}` |
| `DELETE`| `/users/:id`| Delete a user        | N/A |

## 🧪 Testing

### Run Unit Tests
The project includes unit tests for handlers using a mock service.

```bash
go test -v ./internal/handler/...
```

### Manual Testing
You can use `curl` or Postman to test the endpoints.

**Example: Create User**
```bash
curl -X POST http://localhost:8080/users/ \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "dob": "1995-05-15"}'
```

## 📂 Project Structure

```
gotask/
├── cmd/
│   └── server/       # Application entry point
├── db/
│   ├── migrations/   # SQL migration files
│   ├── query/        # SQL queries for sqlc
│   └── sqlc/         # Generated Go code from SQL
├── internal/
│   ├── handler/      # HTTP handlers (Controllers)
│   ├── models/       # Data models and request/response structs
│   ├── routes/       # Route definitions
│   └── service/      # Business logic layer
└── sqlc.yaml         # sqlc configuration
```
# Ainyx
