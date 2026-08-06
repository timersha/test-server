#!/bin/bash

API_URL="http://localhost:8080/api/subscriptions"

next_uuid() {
    if command -v uuidgen &> /dev/null; then
        uuidgen | tr '[:upper:]' '[:lower:]'
    else
        cat /proc/sys/kernel/random/uuid 2>/dev/null || od -x /dev/urandom | head -1 | awk '{print $2$3"-"$4"-"$5"-"$6"-"$7$8$9}'
    fi
}

echo "🚀 Starting database seeding loop..."

create_subscription() {
    local payload=$1
    echo "Sending request..."
    curl -s -X POST "$API_URL" \
        -H "Content-Type: application/json" \
        -d "$payload"
    echo -e "\n-----------------------------------"
}

create_subscription "{
    \"service_name\": \"Netflix\",
    \"price\": 15,
    \"user_id\": \"$(next_uuid)\",
    \"start_date\": \"2026-01-01T00:00:00Z\",
    \"end_date\": \"2026-02-01T00:00:00Z\"
}"

create_subscription "{
    \"service_name\": \"Netflix\",
    \"price\": 15,
    \"user_id\": \"$(next_uuid)\",
    \"start_date\": \"2026-02-01T00:00:00Z\",
    \"end_date\": \"2026-03-01T00:00:00Z\"
}"

create_subscription "{
    \"service_name\": \"Spotify\",
    \"price\": 11,
    \"user_id\": \"$(next_uuid)\",
    \"start_date\": \"2026-01-15T00:00:00Z\",
    \"end_date\": \"2026-02-15T00:00:00Z\"
}"

create_subscription "{
    \"service_name\": \"AWS Cloud\",
    \"price\": 142,
    \"user_id\": \"$(next_uuid)\",
    \"start_date\": \"2026-03-01T00:00:00Z\",
    \"end_date\": \"2026-04-01T00:00:00Z\"
}"

create_subscription "{
    \"service_name\": \"Netflix\",
    \"price\": 15,
    \"user_id\": \"$(next_uuid)\",
    \"start_date\": \"2026-01-01T00:00:00Z\",
    \"end_date\": \"2026-02-01T00:00:00Z\"
}"

create_subscription "{
    \"service_name\": \"ChatGPT Plus\",
    \"price\": 20,
    \"user_id\": \"$(next_uuid)\",
    \"start_date\": \"2026-02-10T00:00:00Z\",
    \"end_date\": \"2026-03-10T00:00:00Z\"
}"

echo "✅ Database population completed successfully!"
