# Data Type Examples

Complete guide to all supported data types in the Key-Value Store.

## Basic Types

### String
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "app_name", "value": "MyApp", "type": "string"}'
```

### Integer
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "max_users", "value": 1000, "type": "int"}'
```

### Double (Float)
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "price", "value": 19.99, "type": "double"}'
```

### Boolean
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "is_active", "value": true, "type": "boolean"}'
```

### JSON Object
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "config",
    "value": {
      "host": "localhost",
      "port": 3000,
      "ssl": true
    },
    "type": "json"
  }'
```

## Array Types

### Generic Array (Mixed Types)
Allows different types in the same array.
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "mixed_data",
    "value": ["text", 123, true, 45.67, null],
    "type": "array"
  }'
```

### Integer Array
Only integers allowed. Type-safe validation.
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user_ids",
    "value": [101, 102, 103, 104, 105],
    "type": "int_array"
  }'
```

**Error Example:**
```bash
# This will fail - strings not allowed in int_array
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "bad_data",
    "value": [1, 2, "three"],
    "type": "int_array"
  }'
# Returns: "All elements must be integers for type 'int_array'"
```

### Double Array
Only floating-point numbers allowed.
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "temperatures",
    "value": [98.6, 99.1, 100.4, 97.8],
    "type": "double_array"
  }'
```

### String Array
Only strings allowed.
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "tags",
    "value": ["golang", "fiber", "sqlite", "rest-api"],
    "type": "string_array"
  }'
```

### Boolean Array
Only booleans allowed.
```bash
curl -X POST http://localhost:3000/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{
    "key": "feature_flags",
    "value": [true, false, true, true, false],
    "type": "bool_array"
  }'
```

## Type Validation

The API validates types strictly:

| Type | Allowed Values | Invalid Examples |
|------|----------------|------------------|
| `string` | Text only | Numbers, booleans |
| `int` | Whole numbers | Decimals, strings |
| `double` | Numbers (int or float) | Strings, booleans |
| `boolean` | true/false only | 1/0, "true"/"false" |
| `array` | Any mixed array | Non-arrays |
| `int_array` | Integer arrays only | Mixed type arrays |
| `double_array` | Number arrays only | String/bool arrays |
| `string_array` | String arrays only | Number/bool arrays |
| `bool_array` | Boolean arrays only | Other type arrays |
| `json` | Objects only | Arrays, primitives |

## Type Conversion

### Automatic Conversions
- `int` → `double` (accepted, converted automatically)
- `int` → `int_array` element (accepted)
- `int` → `double_array` element (accepted, converted)

### Response Types
Values are returned with their original type:
```json
// Integer
{"key": "count", "value": 100, "type": "int", "group": "default"}

// Double
{"key": "price", "value": 19.99, "type": "double", "group": "default"}

// Integer Array
{"key": "ids", "value": [1,2,3], "type": "int_array", "group": "default"}

// String Array
{"key": "tags", "value": ["a","b"], "type": "string_array", "group": "default"}
```

## Use Cases by Type

### string
- Configuration values
- URLs, file paths
- User identifiers
- Text content

### int
- Counters, IDs
- Ports, timeouts
- Quantities

### double
- Prices, monetary values
- Percentages, ratios
- Coordinates (lat/long)
- Scientific measurements

### boolean
- Feature flags
- Status indicators
- Permissions

### int_array
- User IDs, port lists
- Version numbers
- Pagination offsets

### double_array
- Price lists
- Statistical data
- GPS coordinates
- Sensor readings

### string_array
- Tags, categories
- IP whitelists
- Email lists
- File paths

### bool_array
- Permission matrices
- Feature flag sets
- Binary settings

### array (generic)
- When types need to mix
- Legacy data
- Flexible configurations

### json
- Complex configurations
- Nested settings
- API responses
- Structured metadata

## Complete Example: E-commerce Configuration

```bash
# String
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "store_name", "value": "My Store", "type": "string", "group": "store"}'

# Integer
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "max_items_cart", "value": 50, "type": "int", "group": "store"}'

# Double
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "tax_rate", "value": 0.08, "type": "double", "group": "store"}'

# Boolean
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "free_shipping", "value": true, "type": "boolean", "group": "store"}'

# Integer Array
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "featured_product_ids", "value": [101, 205, 308], "type": "int_array", "group": "store"}'

# Double Array
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "discount_tiers", "value": [0.05, 0.10, 0.15, 0.20], "type": "double_array", "group": "store"}'

# String Array
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "accepted_payments", "value": ["credit_card", "paypal", "crypto"], "type": "string_array", "group": "store"}'

# Boolean Array
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{"key": "shipping_options", "value": [true, true, false, true], "type": "bool_array", "group": "store"}'

# JSON
curl -X POST http://localhost:3000/api/v1/kv -H "Content-Type: application/json" \
  -d '{
    "key": "business_hours",
    "value": {
      "monday": {"open": "9:00", "close": "17:00"},
      "tuesday": {"open": "9:00", "close": "17:00"},
      "weekend": {"open": "10:00", "close": "14:00"}
    },
    "type": "json",
    "group": "store"
  }'

# Get all store configuration
curl http://localhost:3000/api/v1/groups/store
```

