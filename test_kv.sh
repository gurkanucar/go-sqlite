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
echo "Tests completed!"
echo "========================================="

