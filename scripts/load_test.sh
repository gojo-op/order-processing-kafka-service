#!/bin/bash

# Load testing script
set -e

API_URL="http://localhost:8080"

echo "Starting load test..."

# Function to create a random order
create_order() {
    local customer_id="customer-$RANDOM"
    local product_id="product-$RANDOM"
    local quantity=$((RANDOM % 5 + 1))
    local unit_price=$(echo "scale=2; $RANDOM/100" | bc)

    curl -s -X POST "$API_URL/api/v1/orders" \
        -H "Content-Type: application/json" \
        -d "{
            \"customer_id\": \"$customer_id\",
            \"currency\": \"USD\",
            \"items\": [
                {
                    \"product_id\": \"$product_id\",
                    \"quantity\": $quantity,
                    \"unit_price\": $unit_price
                }
            ]
        }" | jq -r '.data.id'
}

# Function to update order status
update_status() {
    local order_id=$1
    local statuses=("PROCESSING" "CONFIRMED" "SHIPPED" "DELIVERED")
    local status=${statuses[$RANDOM % ${#statuses[@]}]}

    curl -s -X PUT "$API_URL/api/v1/orders/$order_id/status" \
        -H "Content-Type: application/json" \
        -d "{\"status\": \"$status\"}" > /dev/null
}

# Create multiple orders
echo "Creating orders..."
for i in {1..10}; do
    order_id=$(create_order)
    echo "Created order: $order_id"
    
    # Update status a few times
    for j in {1..3}; do
        sleep 1
        update_status "$order_id"
    done
done

echo "Load test completed!"