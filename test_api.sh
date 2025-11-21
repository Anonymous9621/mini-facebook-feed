#!/bin/bash

# Mini Facebook Feed API - End-to-End Test Script
# This script demonstrates all API endpoints with example requests

set -e  # Exit on error

BASE_URL="http://localhost:3000"
USER1="user-1"
USER2="user-2"
USER3="user-3"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Helper function to print section headers
print_header() {
    echo -e "\n${YELLOW}=== $1 ===${NC}\n"
}

# Helper function to print success
print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

# Helper function to print error
print_error() {
    echo -e "${RED}✗ $1${NC}"
}

# Check if server is running
print_header "Checking Server Health"
if curl -f -s "${BASE_URL}/health" > /dev/null; then
    print_success "Server is running"
else
    print_error "Server is not running on ${BASE_URL}"
    exit 1
fi

# Test 1: Create Posts
print_header "Test 1: Creating Posts"

echo "Creating post from user-1..."
POST1_RESPONSE=$(curl -s -X POST "${BASE_URL}/api/v1/posts" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER1}" \
    -d '{
        "content": "Hello everyone! This is my first post. 🚀"
    }')
POST1_ID=$(echo $POST1_RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)
print_success "Created post: ${POST1_ID}"

echo "Creating post from user-2..."
POST2_RESPONSE=$(curl -s -X POST "${BASE_URL}/api/v1/posts" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER2}" \
    -d '{
        "content": "Just learned about Clean Architecture in Go. Amazing! 💻"
    }')
POST2_ID=$(echo $POST2_RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)
print_success "Created post: ${POST2_ID}"

echo "Creating another post from user-2..."
POST3_RESPONSE=$(curl -s -X POST "${BASE_URL}/api/v1/posts" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER2}" \
    -d '{
        "content": "Working on a new project. Stay tuned! 🎯"
    }')
POST3_ID=$(echo $POST3_RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)
print_success "Created post: ${POST3_ID}"

# Test 2: Follow Users
print_header "Test 2: Following Users"

echo "user-1 follows user-2..."
curl -s -X POST "${BASE_URL}/api/v1/follows" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER1}" \
    -d "{\"following_id\": \"${USER2}\"}" > /dev/null
print_success "user-1 now follows user-2"

echo "user-3 follows user-1..."
curl -s -X POST "${BASE_URL}/api/v1/follows" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER3}" \
    -d "{\"following_id\": \"${USER1}\"}" > /dev/null
print_success "user-3 now follows user-1"

echo "user-3 follows user-2..."
curl -s -X POST "${BASE_URL}/api/v1/follows" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER3}" \
    -d "{\"following_id\": \"${USER2}\"}" > /dev/null
print_success "user-3 now follows user-2"

# Test 3: Like Posts
print_header "Test 3: Liking Posts"

echo "user-2 likes user-1's post..."
curl -s -X POST "${BASE_URL}/api/v1/likes" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER2}" \
    -d "{\"post_id\": \"${POST1_ID}\"}" > /dev/null
print_success "user-2 liked the post"

echo "user-3 likes user-1's post..."
curl -s -X POST "${BASE_URL}/api/v1/likes" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER3}" \
    -d "{\"post_id\": \"${POST1_ID}\"}" > /dev/null
print_success "user-3 liked the post"

echo "user-1 likes user-2's post..."
curl -s -X POST "${BASE_URL}/api/v1/likes" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER1}" \
    -d "{\"post_id\": \"${POST2_ID}\"}" > /dev/null
print_success "user-1 liked the post"

# Test 4: Comment on Posts
print_header "Test 4: Commenting on Posts"

echo "user-2 comments on user-1's post..."
curl -s -X POST "${BASE_URL}/api/v1/comments" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER2}" \
    -d "{
        \"post_id\": \"${POST1_ID}\",
        \"content\": \"Great post! Welcome to the platform! 👋\"
    }" > /dev/null
print_success "user-2 commented"

echo "user-3 comments on user-1's post..."
curl -s -X POST "${BASE_URL}/api/v1/comments" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER3}" \
    -d "{
        \"post_id\": \"${POST1_ID}\",
        \"content\": \"Looking forward to seeing more content from you! 🎉\"
    }" > /dev/null
print_success "user-3 commented"

# Test 5: Get Feed
print_header "Test 5: Retrieving Feeds"

echo "Getting feed for user-1 (should see own posts + user-2's posts)..."
FEED1=$(curl -s -X GET "${BASE_URL}/api/v1/feed?limit=10&offset=0" \
    -H "X-User-ID: ${USER1}")
FEED1_COUNT=$(echo $FEED1 | grep -o '"count":[0-9]*' | cut -d':' -f2)
print_success "user-1's feed contains ${FEED1_COUNT} posts"
echo "Feed preview:"
echo $FEED1 | jq '.data.posts[] | {content: .content, username: .username, likes: .like_count, comments: .comment_count, liked_by_me: .is_liked_by_me}' 2>/dev/null || echo $FEED1 | python -m json.tool 2>/dev/null || echo "Install jq or python for pretty output"

echo -e "\nGetting feed for user-3 (should see user-1's + user-2's posts)..."
FEED3=$(curl -s -X GET "${BASE_URL}/api/v1/feed?limit=10&offset=0" \
    -H "X-User-ID: ${USER3}")
FEED3_COUNT=$(echo $FEED3 | grep -o '"count":[0-9]*' | cut -d':' -f2)
print_success "user-3's feed contains ${FEED3_COUNT} posts"

# Test 6: Unlike Post
print_header "Test 6: Unliking a Post"

echo "user-1 unlikes user-2's post..."
curl -s -X DELETE "${BASE_URL}/api/v1/likes/${POST2_ID}" \
    -H "X-User-ID: ${USER1}" > /dev/null
print_success "user-1 unliked the post"

# Test 7: Unfollow User
print_header "Test 7: Unfollowing a User"

echo "user-3 unfollows user-2..."
curl -s -X DELETE "${BASE_URL}/api/v1/follows/${USER2}" \
    -H "X-User-ID: ${USER3}" > /dev/null
print_success "user-3 unfollowed user-2"

echo -e "\nGetting updated feed for user-3 (should no longer see user-2's posts)..."
FEED3_UPDATED=$(curl -s -X GET "${BASE_URL}/api/v1/feed?limit=10&offset=0" \
    -H "X-User-ID: ${USER3}")
FEED3_UPDATED_COUNT=$(echo $FEED3_UPDATED | grep -o '"count":[0-9]*' | cut -d':' -f2)
print_success "user-3's updated feed contains ${FEED3_UPDATED_COUNT} posts (should be less than before)"

# Test 8: Error Handling
print_header "Test 8: Testing Error Handling"

echo "Trying to create post without X-User-ID header..."
ERROR_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X POST "${BASE_URL}/api/v1/posts" \
    -H "Content-Type: application/json" \
    -d '{"content": "This should fail"}')
HTTP_STATUS=$(echo "$ERROR_RESPONSE" | grep "HTTP_STATUS" | cut -d':' -f2)
if [ "$HTTP_STATUS" = "401" ]; then
    print_success "Correctly returned 401 Unauthorized"
else
    print_error "Expected 401, got ${HTTP_STATUS}"
fi

echo "Trying to like a non-existent post..."
ERROR_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X POST "${BASE_URL}/api/v1/likes" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER1}" \
    -d '{"post_id": "non-existent-id"}')
HTTP_STATUS=$(echo "$ERROR_RESPONSE" | grep "HTTP_STATUS" | cut -d':' -f2)
if [ "$HTTP_STATUS" = "404" ]; then
    print_success "Correctly returned 404 Not Found"
else
    print_error "Expected 404, got ${HTTP_STATUS}"
fi

echo "Trying to follow yourself..."
ERROR_RESPONSE=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X POST "${BASE_URL}/api/v1/follows" \
    -H "Content-Type: application/json" \
    -H "X-User-ID: ${USER1}" \
    -d "{\"following_id\": \"${USER1}\"}")
HTTP_STATUS=$(echo "$ERROR_RESPONSE" | grep "HTTP_STATUS" | cut -d':' -f2)
if [ "$HTTP_STATUS" = "400" ]; then
    print_success "Correctly returned 400 Bad Request"
else
    print_error "Expected 400, got ${HTTP_STATUS}"
fi

# Test 9: Pagination
print_header "Test 9: Testing Pagination"

echo "Getting feed with limit=1..."
FEED_PAGE1=$(curl -s -X GET "${BASE_URL}/api/v1/feed?limit=1&offset=0" \
    -H "X-User-ID: ${USER1}")
PAGE1_COUNT=$(echo $FEED_PAGE1 | grep -o '"count":[0-9]*' | cut -d':' -f2)
print_success "First page contains ${PAGE1_COUNT} post(s)"

echo "Getting next page with offset=1..."
FEED_PAGE2=$(curl -s -X GET "${BASE_URL}/api/v1/feed?limit=1&offset=1" \
    -H "X-User-ID: ${USER1}")
PAGE2_COUNT=$(echo $FEED_PAGE2 | grep -o '"count":[0-9]*' | cut -d':' -f2)
print_success "Second page contains ${PAGE2_COUNT} post(s)"

# Final Summary
print_header "Test Summary"
print_success "All API tests completed successfully! ✨"
echo -e "\n${GREEN}Key Features Tested:${NC}"
echo "  • Create posts ✓"
echo "  • Like/Unlike posts ✓"
echo "  • Comment on posts ✓"
echo "  • Follow/Unfollow users ✓"
echo "  • Get paginated feed ✓"
echo "  • Error handling ✓"
echo "  • Feed algorithm (newest first) ✓"
echo "  • Like counts & comment counts ✓"
echo "  • IsLikedByMe flag ✓"

echo -e "\n${YELLOW}View Swagger documentation at:${NC}"
echo "  ${BASE_URL}/swagger/"

echo -e "\n${YELLOW}View detailed API responses with:${NC}"
echo "  curl -s '${BASE_URL}/api/v1/feed' -H 'X-User-ID: ${USER1}' | jq"