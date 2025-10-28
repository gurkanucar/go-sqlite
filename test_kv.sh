#!/bin/bash

# Test script for Key-Value Store API
# Make sure the server is running before executing this script

BASE_URL="http://localhost:3000/api/v1/kv"

echo "========================================="
echo "Key-Value Store API Test Script"
echo "========================================="
echo ""

echo "1. Health Check"
curl -s http://localhost:3000/health | jq .
echo -e "\n"

echo "========================================="
echo "TESTING ALL DATA TYPES IN DEFAULT GROUP"
echo "========================================="
echo ""

echo "2. Store STRING values"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "app_name",
    "value": "MyApp",
    "type": "string"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "environment",
    "value": "production",
    "type": "string"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "version",
    "value": "1.0.0",
    "type": "string"
  }' | jq .
echo -e "\n"

echo "3. Store INTEGER values"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "max_connections",
    "value": 100,
    "type": "int"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "timeout_seconds",
    "value": 30,
    "type": "int"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "retry_count",
    "value": 3,
    "type": "int"
  }' | jq .
echo -e "\n"

echo "4. Store BOOLEAN values"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "is_active",
    "value": true,
    "type": "boolean"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "debug_mode",
    "value": false,
    "type": "boolean"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "maintenance_mode",
    "value": false,
    "type": "boolean"
  }' | jq .
echo -e "\n"

echo "5. Store ARRAY values"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "tags",
    "value": ["golang", "fiber", "sqlite"],
    "type": "array"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "allowed_ips",
    "value": ["192.168.1.1", "10.0.0.1", "172.16.0.1"],
    "type": "array"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "ports",
    "value": [8080, 8081, 8082],
    "type": "array"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "features",
    "value": [true, false, true, true],
    "type": "array"
  }' | jq .
echo -e "\n"

echo "6. Store JSON OBJECT values"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user_profile",
    "value": {
      "name": "John Doe",
      "email": "john@example.com",
      "age": 30,
      "active": true
    },
    "type": "json"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "server_config",
    "value": {
      "host": "localhost",
      "port": 3000,
      "ssl": false,
      "threads": 4
    },
    "type": "json"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "nested_config",
    "value": {
      "database": {
        "host": "localhost",
        "port": 5432,
        "credentials": {
          "username": "admin",
          "encrypted": true
        }
      },
      "cache": {
        "enabled": true,
        "ttl": 3600
      }
    },
    "type": "json"
  }' | jq .
echo -e "\n"

echo "7. Get specific values by key"
curl -s $BASE_URL/app_name | jq .
echo -e "\n"

curl -s $BASE_URL/max_connections | jq .
echo -e "\n"

curl -s $BASE_URL/is_active | jq .
echo -e "\n"

curl -s $BASE_URL/tags | jq .
echo -e "\n"

curl -s $BASE_URL/user_profile | jq .
echo -e "\n"

echo "8. List all keys in default group"
curl -s $BASE_URL/keys | jq .
echo -e "\n"

echo "9. Get all key-value pairs in default group"
curl -s $BASE_URL/ | jq .
echo -e "\n"

echo "10. Update a value"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "max_connections",
    "value": 200,
    "type": "int"
  }' | jq .
echo -e "\n"

echo "11. Verify update"
curl -s $BASE_URL/max_connections | jq .
echo -e "\n"

echo "12. Delete a key"
curl -s -X DELETE $BASE_URL/app_name | jq .
echo -e "\n"

echo "13. Verify key was deleted (should return 404)"
curl -s $BASE_URL/app_name | jq .
echo -e "\n"

echo "========================================="
echo "GROUP OPERATIONS - DATABASE GROUP"
echo "========================================="
echo ""

echo "14. Store complete database configuration (all data types)"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "host",
    "value": "localhost",
    "type": "string",
    "group": "database"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "port",
    "value": 5432,
    "type": "int",
    "group": "database"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "ssl_enabled",
    "value": true,
    "type": "boolean",
    "group": "database"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "pool_sizes",
    "value": [10, 20, 50],
    "type": "array",
    "group": "database"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "connection_params",
    "value": {
      "max_connections": 100,
      "idle_timeout": 300,
      "connect_timeout": 10
    },
    "type": "json",
    "group": "database"
  }' | jq .
echo -e "\n"

echo "========================================="
echo "GROUP OPERATIONS - REDIS GROUP"
echo "========================================="
echo ""

echo "15. Store complete Redis configuration (all data types)"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "host",
    "value": "redis-server",
    "type": "string",
    "group": "redis"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "port",
    "value": 6379,
    "type": "int",
    "group": "redis"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "cluster_mode",
    "value": false,
    "type": "boolean",
    "group": "redis"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "cluster_nodes",
    "value": ["node1:6379", "node2:6379", "node3:6379"],
    "type": "array",
    "group": "redis"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "cache_config",
    "value": {
      "ttl": 3600,
      "max_memory": "2gb",
      "eviction_policy": "allkeys-lru"
    },
    "type": "json",
    "group": "redis"
  }' | jq .
echo -e "\n"

echo "========================================="
echo "GROUP OPERATIONS - FEATURES GROUP"
echo "========================================="
echo ""

echo "16. Store feature flags (all data types)"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "feature_name",
    "value": "dark_mode",
    "type": "string",
    "group": "features"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "rollout_percentage",
    "value": 50,
    "type": "int",
    "group": "features"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "enabled",
    "value": true,
    "type": "boolean",
    "group": "features"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "allowed_users",
    "value": ["user1", "user2", "admin"],
    "type": "array",
    "group": "features"
  }' | jq .
echo -e "\n"

curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "feature_config",
    "value": {
      "start_date": "2024-01-01",
      "end_date": "2024-12-31",
      "regions": ["US", "EU", "ASIA"]
    },
    "type": "json",
    "group": "features"
  }' | jq .
echo -e "\n"

echo "========================================="
echo "TESTING GROUP OPERATIONS"
echo "========================================="
echo ""

echo "17. List all groups"
curl -s http://localhost:3000/api/v1/groups/ | jq .
echo -e "\n"

echo "18. Get all keys in 'database' group"
curl -s http://localhost:3000/api/v1/groups/database | jq .
echo -e "\n"

echo "19. Get all keys in 'redis' group"
curl -s http://localhost:3000/api/v1/groups/redis | jq .
echo -e "\n"

echo "20. Get all keys in 'features' group"
curl -s http://localhost:3000/api/v1/groups/features | jq .
echo -e "\n"

echo "21. Filter keys by group (using query param)"
curl -s "$BASE_URL/?group=database" | jq .
echo -e "\n"

echo "22. Get specific key 'host' in 'database' group"
curl -s "$BASE_URL/host?group=database" | jq .
echo -e "\n"

echo "23. Get specific key 'host' in 'redis' group (same key, different group!)"
curl -s "$BASE_URL/host?group=redis" | jq .
echo -e "\n"

echo "24. List keys in 'database' group only"
curl -s "$BASE_URL/keys?group=database" | jq .
echo -e "\n"

echo "25. Update a value in specific group"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "port",
    "value": 6380,
    "type": "int",
    "group": "redis"
  }' | jq .
echo -e "\n"

echo "26. Verify update in redis group"
curl -s "$BASE_URL/port?group=redis" | jq .
echo -e "\n"

echo "27. Verify database group port unchanged"
curl -s "$BASE_URL/port?group=database" | jq .
echo -e "\n"

echo "28. Delete a specific key in a specific group"
curl -s -X DELETE "$BASE_URL/feature_name?group=features" | jq .
echo -e "\n"

echo "29. Delete entire 'features' group"
curl -s -X DELETE http://localhost:3000/api/v1/groups/features | jq .
echo -e "\n"

echo "30. Verify features group is deleted (should return empty)"
curl -s http://localhost:3000/api/v1/groups/features | jq .
echo -e "\n"

echo "31. Verify other groups still exist"
curl -s http://localhost:3000/api/v1/groups/ | jq .
echo -e "\n"

echo "========================================="
echo "Tests completed!"
echo "========================================="

