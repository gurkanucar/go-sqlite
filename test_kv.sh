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

echo "2. Store a string value"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "username",
    "value": "john_doe",
    "type": "string"
  }' | jq .
echo -e "\n"

echo "3. Store an integer value"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "age",
    "value": 30,
    "type": "int"
  }' | jq .
echo -e "\n"

echo "4. Store a boolean value"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "is_active",
    "value": true,
    "type": "boolean"
  }' | jq .
echo -e "\n"

echo "5. Store an array"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "tags",
    "value": ["golang", "fiber", "sqlite"],
    "type": "array"
  }' | jq .
echo -e "\n"

echo "6. Store a JSON object"
curl -s -X POST $BASE_URL \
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
  }' | jq .
echo -e "\n"

echo "7. Get a specific value by key"
curl -s $BASE_URL/username | jq .
echo -e "\n"

echo "8. List all keys (without values)"
curl -s $BASE_URL/keys | jq .
echo -e "\n"

echo "9. Get all key-value pairs"
curl -s $BASE_URL/ | jq .
echo -e "\n"

echo "10. Update a value"
curl -s -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -d '{
    "key": "age",
    "value": 31,
    "type": "int"
  }' | jq .
echo -e "\n"

echo "11. Delete a key"
curl -s -X DELETE $BASE_URL/username | jq .
echo -e "\n"

echo "12. Verify key was deleted (should return 404)"
curl -s $BASE_URL/username | jq .
echo -e "\n"

echo "========================================="
echo "GROUP OPERATIONS"
echo "========================================="
echo ""

echo "13. Store keys in different groups"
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
    "key": "host",
    "value": "redis-server",
    "type": "string",
    "group": "redis"
  }' | jq .
echo -e "\n"

echo "14. List all groups"
curl -s http://localhost:3000/api/v1/groups/ | jq .
echo -e "\n"

echo "15. Get all keys in 'database' group"
curl -s http://localhost:3000/api/v1/groups/database | jq .
echo -e "\n"

echo "16. Get all keys in 'redis' group"
curl -s http://localhost:3000/api/v1/groups/redis | jq .
echo -e "\n"

echo "17. Filter keys by group (using query param)"
curl -s "$BASE_URL/?group=database" | jq .
echo -e "\n"

echo "18. Get specific key in specific group"
curl -s "$BASE_URL/host?group=database" | jq .
echo -e "\n"

echo "19. Delete entire 'redis' group"
curl -s -X DELETE http://localhost:3000/api/v1/groups/redis | jq .
echo -e "\n"

echo "20. Verify redis group is deleted"
curl -s http://localhost:3000/api/v1/groups/redis | jq .
echo -e "\n"

echo "========================================="
echo "Tests completed!"
echo "========================================="

