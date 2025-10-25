#!/bin/bash

# Integration test script for rate limiter

BASE_URL="http://localhost:8080"
API_KEY="abc123"

echo "=================================="
echo "Rate Limiter Integration Tests"
echo "=================================="
echo ""

# Test 1: Health check
echo "Test 1: Health Check"
response=$(curl -s -w "\n%{http_code}" ${BASE_URL}/health)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" = "200" ]; then
    echo "✓ Health check passed"
else
    echo "✗ Health check failed (HTTP $http_code)"
fi
echo ""

# Test 2: IP Rate Limiting - Within limit
echo "Test 2: IP Rate Limiting - Within Limit (5 requests)"
success_count=0
for i in {1..5}; do
    response=$(curl -s -w "\n%{http_code}" ${BASE_URL}/api/hello)
    http_code=$(echo "$response" | tail -n1)
    
    if [ "$http_code" = "200" ]; then
        ((success_count++))
    fi
    sleep 0.1
done

if [ "$success_count" = "5" ]; then
    echo "✓ All 5 requests succeeded"
else
    echo "✗ Expected 5 successful requests, got $success_count"
fi
echo ""

# Test 3: IP Rate Limiting - Exceed limit
echo "Test 3: IP Rate Limiting - Exceed Limit (6th request)"
sleep 1  # Wait for rate limit window to reset

# Make 5 requests quickly
for i in {1..5}; do
    curl -s ${BASE_URL}/api/hello > /dev/null
done

# 6th request should be blocked
response=$(curl -s -w "\n%{http_code}" ${BASE_URL}/api/hello)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" = "429" ]; then
    echo "✓ 6th request blocked with HTTP 429"
    if [[ "$body" == *"maximum number of requests"* ]]; then
        echo "✓ Correct error message"
    else
        echo "✗ Incorrect error message: $body"
    fi
else
    echo "✗ Expected HTTP 429, got HTTP $http_code"
fi
echo ""

# Wait for block duration to expire before next test
echo "Waiting 5 seconds for rate limit to reset..."
sleep 5
echo ""

# Test 4: Token Rate Limiting - Within limit
echo "Test 4: Token Rate Limiting - Within Limit (100 req/s for abc123)"
success_count=0
for i in {1..10}; do
    response=$(curl -s -w "\n%{http_code}" -H "API_KEY: ${API_KEY}" ${BASE_URL}/api/data)
    http_code=$(echo "$response" | tail -n1)
    
    if [ "$http_code" = "200" ]; then
        ((success_count++))
    fi
    sleep 0.05
done

if [ "$success_count" = "10" ]; then
    echo "✓ All 10 requests with token succeeded"
else
    echo "✗ Expected 10 successful requests, got $success_count"
fi
echo ""

# Test 5: Token Priority over IP
echo "Test 5: Token Rate Limit takes priority over IP limit"
sleep 1

# First, exceed IP limit without token
for i in {1..6}; do
    curl -s ${BASE_URL}/api/hello > /dev/null
done

# Now try with token (should work because token has higher limit)
response=$(curl -s -w "\n%{http_code}" -H "API_KEY: ${API_KEY}" ${BASE_URL}/api/hello)
http_code=$(echo "$response" | tail -n1)

if [ "$http_code" = "200" ]; then
    echo "✓ Token-based request succeeded despite IP being rate limited"
else
    echo "✗ Expected HTTP 200, got HTTP $http_code"
fi
echo ""

echo "=================================="
echo "Tests completed!"
echo "=================================="
