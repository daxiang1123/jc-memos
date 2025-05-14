#!/bin/bash

# Script to check if AI assistant users exist in Memos
# Usage: ./check-ai-users.sh

# Set admin credentials
ADMIN_USERNAME="admin123"
ADMIN_PASSWORD="Gui_1123"

# Login as admin
echo "Logging in as admin..."
TOKEN_RESPONSE=$(curl -s -X POST http://localhost:8081/api/v1/auth/signin \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$ADMIN_USERNAME\",\"password\":\"$ADMIN_PASSWORD\"}")

ACCESS_TOKEN=$(echo $TOKEN_RESPONSE | grep -o '"access_token":"[^"]*' | sed 's/"access_token":"//')

if [ -z "$ACCESS_TOKEN" ]; then
  echo "Error: Failed to login as admin. Please check your credentials."
  exit 1
fi

echo "Admin login successful."

# Get list of users
echo "Getting list of users..."
USERS_RESPONSE=$(curl -s -X GET http://localhost:8081/api/v1/users \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "Users in the system:"
echo "$USERS_RESPONSE" | grep -o '"username":"[^"]*' | sed 's/"username":"//g' | sort

# Check for specific AI users
echo -e "\nChecking for AI users..."
if echo "$USERS_RESPONSE" | grep -q '"username":"kuakua"'; then
  echo "✅ 'kuakua' user (夸夸小助手) exists in the system."
else
  echo "❌ 'kuakua' user (夸夸小助手) does NOT exist in the system."
fi

if echo "$USERS_RESPONSE" | grep -q '"username":"nengliang"'; then
  echo "✅ 'nengliang' user (能量小助手) exists in the system."
else
  echo "❌ 'nengliang' user (能量小助手) does NOT exist in the system."
fi

# Create missing AI users if needed
create_ai_user() {
  local username=$1
  local password=$2
  local nickname=$3
  
  echo -e "\nCreating AI user: $username ($nickname)..."
  CREATE_RESPONSE=$(curl -s -X POST http://localhost:8081/api/v1/users \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $ACCESS_TOKEN" \
    -d "{\"username\":\"$username\",\"password\":\"$password\",\"nickname\":\"$nickname\",\"role\":\"USER\"}")
  
  if echo "$CREATE_RESPONSE" | grep -q "error"; then
    echo "Error creating user: $CREATE_RESPONSE"
  else
    echo "✅ AI user $username ($nickname) created successfully!"
  fi
}

# Ask if user wants to create missing AI users
if ! echo "$USERS_RESPONSE" | grep -q '"username":"kuakua"' || ! echo "$USERS_RESPONSE" | grep -q '"username":"nengliang"'; then
  echo -e "\nDo you want to create the missing AI users? (y/n)"
  read -r answer
  if [ "$answer" = "y" ]; then
    if ! echo "$USERS_RESPONSE" | grep -q '"username":"kuakua"'; then
      create_ai_user "kuakua" "AiAssistant123" "夸夸小助手"
    fi
    if ! echo "$USERS_RESPONSE" | grep -q '"username":"nengliang"'; then
      create_ai_user "nengliang" "AiAssistant123" "能量小助手"
    fi
  fi
fi

echo -e "\nDone."
