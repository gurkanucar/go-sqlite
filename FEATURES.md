# Key-Value Store Features

## Core Features

### ✅ Groups Support
- Organize keys into logical groups
- Same key can exist in different groups (namespace isolation)
- Default group is "default" if not specified
- Composite unique index on (key, group) combination

### ✅ Simplified Response Format
Responses only include essential fields:
```json
{
  "key": "mykey",
  "value": "myvalue", 
  "type": "string",
  "group": "default"
}
```

**Removed fields:** `id`, `created_at`, `updated_at`

### ✅ Multi-Type Support

**Basic Types:**
- **string** - Text values
- **int** - Integer numbers  
- **double** - Floating-point numbers
- **boolean** - True/false values
- **json** - JSON objects

**Array Types:**
- **array** - Generic array (mixed types)
- **int_array** - Array of integers only
- **double_array** - Array of doubles/floats only
- **string_array** - Array of strings only
- **bool_array** - Array of booleans only

### ✅ WAL Mode
- SQLite Write-Ahead Logging enabled
- Better concurrency (readers don't block writers)
- Improved performance

## API Endpoints

### Key-Value Operations
- `GET /api/v1/kv/` - Get all keys (filter with `?group=`)
- `GET /api/v1/kv/keys` - List keys only (filter with `?group=`)
- `GET /api/v1/kv/:key` - Get by key (filter with `?group=`)
- `POST /api/v1/kv/` - Set/Create (include `"group"` field)
- `DELETE /api/v1/kv/:key` - Delete key (filter with `?group=`)

### Group Operations  
- `GET /api/v1/groups/` - List all groups
- `GET /api/v1/groups/:group` - Get all keys in group
- `DELETE /api/v1/groups/:group` - Delete entire group

## Use Cases

### 1. Configuration Management
```bash
# Database config
POST {"key": "host", "value": "localhost", "type": "string", "group": "database"}
POST {"key": "port", "value": 5432, "type": "int", "group": "database"}

# Redis config  
POST {"key": "host", "value": "redis", "type": "string", "group": "redis"}
POST {"key": "port", "value": 6379, "type": "int", "group": "redis"}

# Same keys, different namespaces!
```

### 2. Feature Flags
```bash
POST {"key": "new_ui", "value": true, "type": "boolean", "group": "features"}
POST {"key": "beta_access", "value": false, "type": "boolean", "group": "features"}
```

### 3. Multi-Tenant Settings
```bash
POST {"key": "theme", "value": "dark", "type": "string", "group": "tenant_1"}
POST {"key": "theme", "value": "light", "type": "string", "group": "tenant_2"}
```

## Database Schema

```
KeyValue Table:
- id (primary key, hidden from JSON)
- key (string, part of unique index)
- value (text)
- type (string: string/int/boolean/array/json)
- group (string, part of unique index, default: "default")
- created_at (hidden from JSON)
- updated_at (hidden from JSON)
- deleted_at (soft delete, hidden from JSON)

Indexes:
- Composite unique index on (key, group)
- Index on group for fast filtering
- Index on deleted_at for soft deletes
```

## Examples

See:
- `README.md` - Complete documentation
- `QUICKSTART.md` - Quick reference
- `test_kv.sh` - Automated test script
- `examples/client_example.go` - Go client example

