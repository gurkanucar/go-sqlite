# Quick Start Guide

## Start the Server

```bash
go run main.go
```

The server will start on `http://localhost:3000`

## Quick Examples

### 1. Store a String
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "name", "value": "John", "type": "string"}'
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

