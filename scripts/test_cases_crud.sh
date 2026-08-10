#!/usr/bin/env bash

set -euo pipefail

BASE_URL="${API_URL:-http://localhost:8080/api}"
VALID_USER_ID="9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"
VALID_START_DATE="2026-01-01T00:00:00Z"
VALID_END_DATE="2026-12-31T00:00:00Z"

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[0;33m'
RED='\033[0;31m'
NC='\033[0;0m'

print_header() {
    echo -e "\n${BLUE}======================================================================${NC}"
    echo -e "${BLUE}▶ $1${NC}"
    echo -e "${BLUE}======================================================================${NC}"
}

test_get_subscriptions() {
    print_header "RUNNING: Get Subscriptions (All)"
    curl -i -X GET "${BASE_URL}/subscriptions?limit=10&offset=0" -H "Accept: application/json"
}

test_get_subscription() {
    print_header "RUNNING: Get Subscription (Single)"
    curl -i -X GET "${BASE_URL}/subscription?id=2" -H "Accept: application/json"
}

test_create_subscription() {
    print_header "RUNNING: Create Subscription"
    curl -i -X POST "${BASE_URL}/subscriptions" -H "Content-Type: application/json" \
      -d '{"user_id":"'"${VALID_USER_ID}"'","service_name":"Spotify","price":1099,"start_date":"'"${VALID_START_DATE}"'","end_date":"'"${VALID_END_DATE}"'"}'
}

test_update_subscription() {
    print_header "RUNNING: Update Subscription"
    curl -i -X PUT "${BASE_URL}/subscriptions" -H "Content-Type: application/json" \
      -d '{"id":2,"user_id":"'"${VALID_USER_ID}"'","service_name":"Spotify Premium","price":1499,"start_date":"'"${VALID_START_DATE}"'","end_date":"'"${VALID_END_DATE}"'"}'
}

test_delete_subscription() {
    print_header "RUNNING: Delete Subscription"
    curl -i -X DELETE "${BASE_URL}/subscriptions?id=2"
}

test_sum_case1() {
    print_header "RUNNING: CASE 1 - Analytics Valid Filter (Success 200)"
    curl -i -X POST "${BASE_URL}/subscriptions/sum" -H "Content-Type: application/json" \
      -d '{"start_date":"'"${VALID_START_DATE}"'","end_date":"'"${VALID_END_DATE}"'","user_id":"'"${VALID_USER_ID}"'","service_name":"Netflix"}'
}

test_sum_case2() {
    print_header "RUNNING: CASE 2 - Analytics Optional Omitted (Success 200)"
    curl -i -X POST "${BASE_URL}/subscriptions/sum" -H "Content-Type: application/json" \
      -d '{"start_date":"'"${VALID_START_DATE}"'","end_date":"'"${VALID_END_DATE}"'","user_id":"'"${VALID_USER_ID}"'"}'
}

test_sum_case3() {
    print_header "RUNNING: CASE 3 - Analytics Missing StartDate (Bad Request 400)"
    curl -i -X POST "${BASE_URL}/subscriptions/sum" -H "Content-Type: application/json" \
      -d '{"end_date":"'"${VALID_END_DATE}"'","user_id":"'"${VALID_USER_ID}"'","service_name":"Netflix"}'
}

test_sum_case4() {
    print_header "RUNNING: CASE 4 - Analytics Missing UserId (Bad Request 400)"
    curl -i -X POST "${BASE_URL}/subscriptions/sum" -H "Content-Type: application/json" \
      -d '{"start_date":"'"${VALID_START_DATE}"'","end_date":"'"${VALID_END_DATE}"'","service_name":"Netflix"}'
}

test_sum_case5() {
    print_header "RUNNING: CASE 5 - Analytics Inverted Dates (Bad Request 400)"
    curl -i -X POST "${BASE_URL}/subscriptions/sum" -H "Content-Type: application/json" \
      -d '{"start_date":"2026-12-31T00:00:00Z","end_date":"2026-01-01T00:00:00Z","user_id":"'"${VALID_USER_ID}"'","service_name":"Netflix"}'
}

test_sum_case6() {
    print_header "RUNNING: CASE 6 - Analytics Trailing Comma (Unprocessable Entity 422)"
    curl -i -X POST "${BASE_URL}/subscriptions/sum" -H "Content-Type: application/json" \
      -d '{"start_date":"'"${VALID_START_DATE}"'","end_date":"'"${VALID_END_DATE}"'","user_id":"'"${VALID_USER_ID}"'",}'
}

execute_case() {
    local target_item="$1"
    case "${target_item}" in
        get_subscriptions)   test_get_subscriptions ;;
        get_subscription)    test_get_subscription ;;
        create_subscription) test_create_subscription ;;
        update_subscription) test_update_subscription ;;
        delete_subscription) test_delete_subscription ;;
        sum_case1)               test_sum_case1 ;;
        sum_case2)               test_sum_case2 ;;
        sum_case3)               test_sum_case3 ;;
        sum_case4)               test_sum_case4 ;;
        sum_case5)               test_sum_case5 ;;
        sum_case6)               test_sum_case6 ;;
        help|-h|--help)
            print_usage
            exit 0
            ;;
        *)
            echo -e "${RED}Error: Unrecognized declaration argument '${target_item}'${NC}"
            print_usage
            exit 1
            ;;
    esac
}

if [ $# -eq 0 ]; then
    echo -e "${YELLOW}No specific case declared. Running entire test matrix suite...${NC}"
    execute_case "get_subscriptions"
else
    for action in "$@"; do
        execute_case "$action"
    done
fi
