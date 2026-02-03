#!/bin/bash

BASE_URL="http://localhost:8080/api/v1/system"
TOKEN="YOUR_JWT_TOKEN_HERE"

# 1. List Roles
echo "Listing Roles..."
curl -X GET "$BASE_URL/roles?limit=10" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json"
echo -e "\n"

# 2. Create Role
echo "Creating Role..."
curl -X POST "$BASE_URL/roles" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
        "slug": "test.role",
        "name": "Test Role",
        "description": "A role created for testing",
        "permissions": ["reels.approve", "users.manage"]
     }'
echo -e "\n"

# 3. Update Role (Replace ID with actual ID)
ROLE_ID="REPLACE_WITH_ID"
echo "Updating Role $ROLE_ID..."
curl -X PUT "$BASE_URL/roles/$ROLE_ID" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
        "name": "Updated Test Role",
        "permissions": ["reels.approve", "reels.reject"]
     }'
echo -e "\n"

# 4. Assign Role to User
USER_ID="REPLACE_WITH_USER_ID"
echo "Assigning Role to User $USER_ID..."
curl -X POST "$BASE_URL/users/$USER_ID/roles" \
     -H "Authorization: Bearer $TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
        "role_id": "'$ROLE_ID'"
     }'
echo -e "\n"

# 5. Get User Roles
echo "Getting User Roles for $USER_ID..."
curl -X GET "$BASE_URL/users/$USER_ID/roles" \
     -H "Authorization: Bearer $TOKEN"
echo -e "\n"

# 6. Revoke Role from User
echo "Revoking Role $ROLE_ID from User $USER_ID..."
curl -X DELETE "$BASE_URL/system/users/$USER_ID/roles/$ROLE_ID" \
     -H "Authorization: Bearer $TOKEN"
echo -e "\n"

# 7. Delete Role
echo "Deleting Role $ROLE_ID..."
curl -X DELETE "$BASE_URL/roles/$ROLE_ID" \
     -H "Authorization: Bearer $TOKEN"
echo -e "\n"
