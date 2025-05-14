#!/bin/bash

# Script to create an AI assistant user in Memos
# Usage: ./create-ai-user.sh <username> <password> <nickname>

USERNAME=${1:-"kuakua"}
PASSWORD=${2:-"AiAssistant123"}
NICKNAME=${3:-"夸夸小助手"}

echo "Creating AI assistant user..."
echo "Username: $USERNAME"
echo "Nickname: $NICKNAME"

# Check if the memos server is running
if ! curl -s http://localhost:8081/api/v1/health > /dev/null; then
  echo "Error: Memos server is not running. Please start the server first."
  exit 1
fi

# Get auth token (need to be logged in as admin)
echo "Please enter admin credentials to create the AI user:"
read -p "Admin Username: " ADMIN_USERNAME
read -s -p "Admin Password: " ADMIN_PASSWORD
echo

# Login as admin
TOKEN_RESPONSE=$(curl -s -X POST http://localhost:8081/api/v1/auth/signin \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$ADMIN_USERNAME\",\"password\":\"$ADMIN_PASSWORD\"}")

ACCESS_TOKEN=$(echo $TOKEN_RESPONSE | grep -o '"access_token":"[^"]*' | sed 's/"access_token":"//')

if [ -z "$ACCESS_TOKEN" ]; then
  echo "Error: Failed to login as admin. Please check your credentials."
  exit 1
fi

echo "Admin login successful."

# Create AI user
USER_RESPONSE=$(curl -s -X POST http://localhost:8081/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\",\"nickname\":\"$NICKNAME\",\"role\":\"USER\"}")

if echo $USER_RESPONSE | grep -q "error"; then
  echo "Error creating user: $USER_RESPONSE"
  exit 1
fi

echo "AI assistant user created successfully!"
echo "Please update your config/dify.yaml file with the following information:"
echo "  - name: \"$NICKNAME\""
echo "    apiKey: \"your-dify-api-key\""
echo "    CreatorUsername: \"$USERNAME\""
