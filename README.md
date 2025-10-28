# SQLite Go - Fiber + GORM + SQLite

A RESTful API built with Go Fiber, GORM, and SQLite database.

## Features

- ⚡ Fast and lightweight using Fiber framework
- 🗄️ SQLite database with GORM ORM
- 🔄 Full CRUD operations for User entity
- 📝 Request logging middleware
- 🛡️ CORS support
- 🚀 Auto-migration on startup
- ⚕️ Health check endpoint

## Project Structure

```
sqlite_go/
├── database/
│   └── database.go       # Database connection setup
├── models/
│   └── user.go          # User model and request structs
├── handlers/
│   └── user_handler.go  # User CRUD handlers
├── routes/
│   └── routes.go        # Route definitions
├── main.go              # Application entry point
├── go.mod               # Go module dependencies
└── README.md            # This file
```

## Prerequisites

- Go 1.24 or higher

## Installation

1. Clone or navigate to the project directory:
```bash
cd /Users/gurkanucar/projects/sqlite_go
```

2. Install dependencies:
```bash
go mod download
```

3. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:3000`

## API Endpoints

### Health Check
```
GET /health
```

### Users

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/users` | Get all users |
| GET | `/api/v1/users/:id` | Get user by ID |
| POST | `/api/v1/users` | Create a new user |
| PUT | `/api/v1/users/:id` | Update user by ID |
| DELETE | `/api/v1/users/:id` | Delete user by ID |

## Example Requests

### Create User
```bash
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "age": 30
  }'
```

### Get All Users
```bash
curl http://localhost:3000/api/v1/users
```

### Get User by ID
```bash
curl http://localhost:3000/api/v1/users/1
```

### Update User
```bash
curl -X PUT http://localhost:3000/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "age": 31
  }'
```

### Delete User
```bash
curl -X DELETE http://localhost:3000/api/v1/users/1
```

## Database

The application uses SQLite with a database file named `app.db` that will be created automatically in the project root when you first run the application.

The database schema is automatically migrated on startup using GORM's AutoMigrate feature.

## Building for Production

Build the binary:
```bash
go build -o bin/app main.go
```

Run the binary:
```bash
./bin/app
```

## Technologies Used

- [Go Fiber](https://gofiber.io/) - Express-inspired web framework
- [GORM](https://gorm.io/) - ORM library for Go
- [SQLite](https://www.sqlite.org/) - Embedded database

## License

MIT

