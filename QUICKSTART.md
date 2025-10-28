# Quick Start Guide

## Start the Server

```bash
go run main.go
```

The server will start on `http://localhost:3000`

## Response Format

Responses contain only: `key`, `value`, `type`, and `group` (no id or timestamps)

## Quick Examples

### 1. Store a String
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "name", "value": "John", "type": "string"}'
```

### 1b. Store a String in a Group
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "host", "value": "localhost", "type": "string", "group": "database"}'
```

### 2. Store an Integer
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "age", "value": 30, "type": "int"}'
```

### 3. Store a Boolean
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "active", "value": true, "type": "boolean"}'
```

### 4. Store an Array
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "tags", "value": ["go", "fiber", "sqlite"], "type": "array"}'
```

### 5. Store JSON
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "config", "value": {"host": "localhost", "port": 3000}, "type": "json"}'
```

### 6. Get a Value
```bash
curl http://localhost:3000/api/v1/kv/name
```

### 7. List All Keys
```bash
curl http://localhost:3000/api/v1/kv/keys
```

### 8. Get All Key-Value Pairs
```bash
curl http://localhost:3000/api/v1/kv/
```

### 9. Delete a Key
```bash
curl -X DELETE http://localhost:3000/api/v1/kv/name
```

## Group Operations

### 10. List All Groups
```bash
curl http://localhost:3000/api/v1/groups/
```

### 11. Get All Keys in a Group
```bash
curl http://localhost:3000/api/v1/groups/database
```

### 12. Filter by Group
```bash
# Get all keys in "database" group
curl http://localhost:3000/api/v1/kv/?group=database

# Get specific key in "database" group
curl http://localhost:3000/api/v1/kv/host?group=database
```

### 13. Delete Entire Group
```bash
curl -X DELETE http://localhost:3000/api/v1/groups/database
```

## Run the Test Script

```bash
./test_kv.sh
```

## Run the Go Client Example

```bash
go run examples/client_example.go
```

## Build for Production

```bash
go build -o bin/kvstore main.go
./bin/kvstore
```

---

For full documentation, see [README.md](README.md)

