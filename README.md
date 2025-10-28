# SQLite Go - Key-Value Store with Fiber + GORM + SQLite

A high-performance Key-Value Store API built with Go Fiber, GORM, and SQLite database with WAL mode enabled.

## Features

- ⚡ Fast and lightweight using Fiber framework
- 🗄️ SQLite database with GORM ORM and WAL mode
- 🔑 Key-Value store supporting multiple data types (string, int, boolean, array, JSON)
- 🔄 Full CRUD operations for key-value pairs
- 📝 Request logging middleware
- 🛡️ CORS support
- 🚀 Auto-migration on startup
- ⚕️ Health check endpoint
- 💾 Type-safe value storage and retrieval

## Project Structure

```
sqlite_go/
├── database/
│   └── database.go       # Database connection setup (WAL mode enabled)
├── models/
│   └── kv.go            # KeyValue model and request/response structs
├── handlers/
│   └── kv_handler.go    # Key-Value CRUD handlers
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

## Supported Data Types

### Basic Types
- **string** - Text values
- **int** - Integer numbers
- **double** - Floating-point numbers
- **boolean** - True/false values
- **json** - JSON objects

### Array Types
- **array** - Generic array (mixed types)
- **int_array** - Array of integers only
- **double_array** - Array of doubles/floats only
- **string_array** - Array of strings only
- **bool_array** - Array of booleans only

## Groups

Keys can be organized into **groups** for better organization. Each key belongs to a group (defaults to "default" if not specified). The same key can exist in different groups, allowing for namespace isolation.

## API Endpoints

### Health Check
```
GET /health
```

### Key-Value Operations

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/kv/` | Get all key-value pairs (supports `?group=` filter) |
| GET | `/api/v1/kv/keys` | List all keys (supports `?group=` filter) |
| GET | `/api/v1/kv/:key` | Get value by key (supports `?group=` filter) |
| POST | `/api/v1/kv/` | Set/Create key-value pair (optional `group` field) |
| PUT | `/api/v1/kv/:key` | Update key-value pair |
| DELETE | `/api/v1/kv/:key` | Delete key-value pair (supports `?group=` filter) |

### Group Operations

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/groups/` | List all group names |
| GET | `/api/v1/groups/:group` | Get all key-value pairs in a group |
| DELETE | `/api/v1/groups/:group` | Delete all keys in a group |

## Response Format

All responses now return only the essential fields:
```json
{
  "key": "mykey",
  "value": "myvalue",
  "type": "string",
  "group": "default"
}
```

No `id`, `created_at`, or `updated_at` fields are included in responses.

## Example Requests

### Store a String (Default Group)
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "username",
    "value": "john_doe",
    "type": "string"
  }'
```

### Store a String in a Specific Group
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "db_host",
    "value": "localhost",
    "type": "string",
    "group": "database"
  }'
```

### Store an Integer
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "age",
    "value": 30,
    "type": "int"
  }'
```

### Store a Boolean
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "is_active",
    "value": true,
    "type": "boolean"
  }'
```

### Store an Array
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "tags",
    "value": ["golang", "fiber", "sqlite"],
    "type": "array"
  }'
```

### Store a JSON Object
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user_profile",
    "value": {
      "name": "John Doe",
      "email": "john@example.com",
      "preferences": {
        "theme": "dark",
        "notifications": true
      }
    },
    "type": "json"
  }'
```

### Get a Value by Key
```bash
curl http://localhost:3000/api/v1/kv/username
```

### Get All Key-Value Pairs
```bash
curl http://localhost:3000/api/v1/kv/
```

### List All Keys
```bash
curl http://localhost:3000/api/v1/kv/keys
```

### Update a Value
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "age",
    "value": 31,
    "type": "int"
  }'
```

### Delete a Key
```bash
curl -X DELETE http://localhost:3000/api/v1/kv/username
```

### Working with Groups

#### List All Groups
```bash
curl http://localhost:3000/api/v1/groups/
```

#### Get All Keys in a Group
```bash
curl http://localhost:3000/api/v1/groups/database
```

#### Filter Keys by Group
```bash
# Get all keys in "database" group
curl http://localhost:3000/api/v1/kv/?group=database

# Get specific key in "database" group
curl http://localhost:3000/api/v1/kv/db_host?group=database

# List keys in "database" group
curl http://localhost:3000/api/v1/kv/keys?group=database
```

#### Delete Entire Group
```bash
curl -X DELETE http://localhost:3000/api/v1/groups/database
```

### Example: Organizing Configuration by Groups

```bash
# Database configuration
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "host", "value": "localhost", "type": "string", "group": "database"}'

curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "port", "value": 5432, "type": "int", "group": "database"}'

# Redis configuration
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "host", "value": "redis-server", "type": "string", "group": "redis"}'

curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "port", "value": 6379, "type": "int", "group": "redis"}'

# Now you can have the same key "host" and "port" in different groups!
```

## Database

The application uses SQLite with a database file named `app.db` that will be created automatically in the project root when you first run the application.

### WAL Mode
The database runs in **WAL (Write-Ahead Logging)** mode for:
- Better concurrency (readers don't block writers)
- Improved performance
- Enhanced data integrity

The database schema is automatically migrated on startup using GORM's AutoMigrate feature.

## Testing the API

A test script is provided to demonstrate all API functionality:

```bash
# Start the server in one terminal
go run main.go

# Run the test script in another terminal
./test_kv.sh
```

The test script will:
1. Check server health
2. Store different data types (string, int, boolean, array, JSON)
3. Retrieve values by key
4. List all keys
5. Update a value
6. Delete a key

## Building for Production

Build the binary:
```bash
go build -o bin/kvstore main.go
```

Run the binary:
```bash
./bin/kvstore
```

## Go Client Example

A Go client example is provided in `examples/client_example.go`:

```bash
# Make sure the server is running first
go run main.go

# In another terminal, run the example
go run examples/client_example.go
```

This example demonstrates:
- Setting values of different types
- Retrieving values
- Deleting values
- Error handling

## Technologies Used

- [Go Fiber](https://gofiber.io/) - Express-inspired web framework
- [GORM](https://gorm.io/) - ORM library for Go
- [SQLite](https://www.sqlite.org/) - Embedded database

## Use Cases

This key-value store is perfect for:
- **Configuration Management** - Store application settings
- **Feature Flags** - Enable/disable features dynamically
- **Cache Layer** - Simple caching for frequently accessed data
- **Session Storage** - Store user session data
- **Metadata Storage** - Store arbitrary metadata for your applications
- **Settings & Preferences** - User preferences and app settings

## License

MIT

