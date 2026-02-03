#!/bin/bash

BASE_URL="http://localhost:8080/api/v1/system"
TOKEN="YOUR_JWT_TOKEN_HERE"

# 1. List Permissions
echo "Listing Permissions..."
curl -X GET "$BASE_URL/permissions?limit=10" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json"
echo -e "\n"

# 2. Create Permission
echo "Creating Permission..."
curl -X POST "$BASE_URL/permissions" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
        "slug": "test.permission",
        "name": "Test Permission",
        "description": "A permission created for testing",
        "module": "test"
     }'
echo -e "\n"

# 3. Update Permission (Replace ID with actual ID from list or create)
PERMISSION_ID="REPLACE_WITH_ID"
echo "Updating Permission $PERMISSION_ID..."
curl -X PUT "$BASE_URL/permissions/$PERMISSION_ID" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
        "name": "Updated Test Permission",
        "description": "Updated description"
     }'
echo -e "\n"

# 4. Delete Permission
echo "Deleting Permission $PERMISSION_ID..."
curl -X DELETE "$BASE_URL/permissions/$PERMISSION_ID" \
     -H "Authorization: Bearer $TOKEN"
echo -e "\n"
