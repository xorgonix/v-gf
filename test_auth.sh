#!/bin/bash
# Build the server
go build -o vdc.exe ./cmd/server/ 2>&1
if [ $? -ne 0 ]; then
    echo "BUILD FAILED"
    exit 1
fi
echo "Build OK"

# Start server in background
./vdc.exe serve --dev &
SERVER_PID=$!
echo "Server PID: $SERVER_PID"

# Wait for startup
sleep 5

# Test pages
echo "=== Testing page loads ==="
echo "register: $(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8090/register)"
echo "login: $(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8090/login)"
echo "forgot-password: $(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8090/forgot-password)"

# Test registration
echo ""
echo "=== Testing registration ==="
REG_RESP=$(curl -s -D - -o /dev/null -X POST http://127.0.0.1:8090/register \
    -d "name=TestUser&email=usertest@test.com&password=SecurePass123&confirm_password=SecurePass123&redirect=%2F" \
    2>&1)
echo "$REG_RESP" | grep -E "HTTP/|Location|Set-Cookie"
echo "Registration status: $(echo "$REG_RESP" | head -1 | grep -oP '\d+')"

# Extract auth_token cookie from response
TOKEN=$(echo "$REG_RESP" | grep "Set-Cookie:" | grep -oP 'auth_token=\K[^;]+')
echo "Got token: ${TOKEN:0:20}..."

# Test login with new account
echo ""
echo "=== Testing login ==="
LOGIN_RESP=$(curl -s -D - -o /dev/null -X POST http://127.0.0.1:8090/login \
    -d "email=usertest@test.com&password=SecurePass123&redirect=%2F" \
    2>&1)
echo "$LOGIN_RESP" | grep -E "HTTP/|Location|Set-Cookie"

# Extract login token
LOGIN_TOKEN=$(echo "$LOGIN_RESP" | grep "Set-Cookie:" | grep -oP 'auth_token=\K[^;]+')
echo "Login token: ${LOGIN_TOKEN:0:20}..."

# Test accessing protected page with token
echo ""
echo "=== Testing authenticated access ==="
echo "settings with token: $(curl -s -o /dev/null -w '%{http_code}' -b "auth_token=$LOGIN_TOKEN" http://127.0.0.1:8090/settings)"
echo "settings without token: $(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8090/settings)"

# Test login with wrong password
echo ""
echo "=== Testing wrong password ==="
WRONG_RESP=$(curl -s -D - -o /dev/null -X POST http://127.0.0.1:8090/login \
    -d "email=usertest@test.com&password=WrongPass123&redirect=%2F" \
    2>&1)
echo "Wrong password status: $(echo "$WRONG_RESP" | head -1 | grep -oP '\d+')"
echo "Wrong password redirect: $(echo "$WRONG_RESP" | grep -oP 'Location: \K.*')"

# Test logout
echo ""
echo "=== Testing logout ==="
LOGOUT_RESP=$(curl -s -D - -o /dev/null -b "auth_token=$LOGIN_TOKEN" http://127.0.0.1:8090/auth/logout 2>&1)
echo "$LOGOUT_RESP" | grep -E "HTTP/|Location|Set-Cookie"

# Cleanup
kill $SERVER_PID 2>/dev/null
echo ""
echo "=== Done ==="
