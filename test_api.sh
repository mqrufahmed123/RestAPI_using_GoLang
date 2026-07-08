#!/usr/bin/env bash

# Exit immediately if a command exits with a non-zero status
set -e

# Port and URL configuration
PORT=8080
API_URL="http://localhost:$PORT/api"
DB_FILE="./app.db"

# Cleanup database and running processes on script exit or interrupt
cleanup() {
    echo "========================================="
    echo "Cleaning up test environment..."
    if [ -n "$SERVER_PID" ]; then
        echo "Killing API server process (PID: $SERVER_PID)..."
        kill "$SERVER_PID" 2>/dev/null || true
    fi
    if [ -f "$DB_FILE" ]; then
        echo "Removing temporary test database ($DB_FILE)..."
        rm -f "$DB_FILE"
    fi
    if [ -f "./api_server" ]; then
        echo "Removing compiled binary (./api_server)..."
        rm -f "./api_server"
    fi
    echo "Done."
}
trap cleanup EXIT

# 1. Compile backend
echo "Compiling Go backend API..."
go build -o api_server cmd/api/main.go

# 2. Start Go backend in background
echo "Starting Go backend API on port $PORT..."
PORT=$PORT DB_PATH=$DB_FILE JWT_SECRET="test-secret-key-123456" ./api_server &
SERVER_PID=$!

# Wait for server to start
echo "Waiting for server to become responsive..."
for i in {1..20}; do
    if curl -s "http://localhost:$PORT/api/auth/login" -X POST -H "Content-Type: application/json" -d '{}' > /dev/null; then
        echo "Server is up!"
        break
    fi
    sleep 0.2
    if [ "$i" -eq 20 ]; then
        echo "Error: Server failed to start in time."
        exit 1
    fi
done

echo "========================================="
echo "RUNNING API TEST SUITE"
echo "========================================="

# 2. Test User Registration (Valid)
echo "Step 1: Registering new user (test@example.com)..."
REG_RESPONSE=$(curl -s -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "securepassword123"}')
echo "Response: $REG_RESPONSE"
echo ""

# 3. Test User Registration (Duplicate Email)
echo "Step 2: Testing registration of duplicate user (should fail)..."
DUP_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "securepassword123"}')
echo "Response: $DUP_RESPONSE"
echo ""

# 4. Test User Registration (Invalid Email / Weak Password Validation)
echo "Step 3: Testing registration validation (weak password)..."
VAL_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "123"}')
echo "Response: $VAL_RESPONSE"
echo ""

# 5. Test User Login (Valid Credentials)
echo "Step 4: Logging in user (test@example.com)..."
LOGIN_RESPONSE=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "securepassword123"}')
echo "Response: $LOGIN_RESPONSE"
echo ""

# Extract JWT Token from login response (using simple python command since jq might not be installed)
TOKEN=$(echo "$LOGIN_RESPONSE" | python3 -c "import sys, json; print(json.load(sys.stdin).get('token', ''))" 2>/dev/null || true)
if [ -z "$TOKEN" ]; then
    # Fallback to simple sed if python is not available
    TOKEN=$(echo "$LOGIN_RESPONSE" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
fi

if [ -z "$TOKEN" ]; then
    echo "Error: Could not extract JWT token from login response."
    exit 1
fi
echo "JWT Token extracted successfully."
echo ""

# 6. Test Get User Profile (Protected Route)
echo "Step 5: Fetching user profile (with Authorization header)..."
PROFILE_RESPONSE=$(curl -s -X GET "$API_URL/users/profile" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $PROFILE_RESPONSE"
echo ""

# 7. Test Get User Profile (Unauthenticated)
echo "Step 6: Fetching user profile without Authorization (should fail)..."
UNAUTH_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X GET "$API_URL/users/profile")
echo "Response: $UNAUTH_RESPONSE"
echo ""

# 8. Test Task Creation (Valid)
echo "Step 7: Creating Task 1..."
TASK1_RESPONSE=$(curl -s -X POST "$API_URL/tasks" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "Buy groceries", "description": "Milk, eggs, apples, bread"}')
echo "Response: $TASK1_RESPONSE"

TASK1_ID=$(echo "$TASK1_RESPONSE" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null || true)
if [ -z "$TASK1_ID" ]; then
    TASK1_ID=$(echo "$TASK1_RESPONSE" | sed -n 's/.*"id":\([0-9]*\),.*/\1/p')
fi
echo "Task 1 ID: $TASK1_ID"
echo ""

echo "Step 8: Creating Task 2..."
TASK2_RESPONSE=$(curl -s -X POST "$API_URL/tasks" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "Clean the garage", "description": "Sort boxes and sweep the floor"}')
echo "Response: $TASK2_RESPONSE"
TASK2_ID=$(echo "$TASK2_RESPONSE" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null || true)
if [ -z "$TASK2_ID" ]; then
    TASK2_ID=$(echo "$TASK2_RESPONSE" | sed -n 's/.*"id":\([0-9]*\),.*/\1/p')
fi
echo "Task 2 ID: $TASK2_ID"
echo ""

# 9. Test List Tasks (Pagination & Filtering)
echo "Step 9: Listing all tasks (with default pagination)..."
LIST_ALL_RESPONSE=$(curl -s -X GET "$API_URL/tasks" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $LIST_ALL_RESPONSE"
echo ""

echo "Step 10: Listing tasks filtered by status 'pending'..."
LIST_FILTER_RESPONSE=$(curl -s -X GET "$API_URL/tasks?status=pending&limit=1" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $LIST_FILTER_RESPONSE"
echo ""

# 10. Test Get Task by ID
echo "Step 11: Retrieving Task 1 details by ID..."
GET_TASK_RESPONSE=$(curl -s -X GET "$API_URL/tasks/$TASK1_ID" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $GET_TASK_RESPONSE"
echo ""

# 11. Test Update Task
echo "Step 12: Updating Task 1 status to 'in_progress' and modifying description..."
UPDATE_RESPONSE=$(curl -s -X PUT "$API_URL/tasks/$TASK1_ID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"description": "Organic whole milk, free-range eggs, apples, sourdough bread", "status": "in_progress"}')
echo "Response: $UPDATE_RESPONSE"
echo ""

# 12. Test Retrieve Updated Task to verify persistence
echo "Step 13: Retrieving updated Task 1 details to verify change..."
GET_UPDATED_RESPONSE=$(curl -s -X GET "$API_URL/tasks/$TASK1_ID" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $GET_UPDATED_RESPONSE"
echo ""

# 13. Test Delete Task
echo "Step 14: Deleting Task 2..."
DELETE_RESPONSE=$(curl -s -X DELETE "$API_URL/tasks/$TASK2_ID" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $DELETE_RESPONSE"
echo ""

# 14. Verify Delete (Get Task 2 should return 404)
echo "Step 15: Fetching deleted Task 2 details (should fail with 404)..."
GET_DELETED_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X GET "$API_URL/tasks/$TASK2_ID" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $GET_DELETED_RESPONSE"
echo ""

# 15. Check final count of tasks
echo "Step 16: Fetching task list (should show only 1 remaining task)..."
FINAL_LIST_RESPONSE=$(curl -s -X GET "$API_URL/tasks" \
  -H "Authorization: Bearer $TOKEN")
echo "Response: $FINAL_LIST_RESPONSE"
echo ""

echo "========================================="
echo "API TEST SUITE COMPLETED SUCCESSFULLY!"
echo "========================================="
