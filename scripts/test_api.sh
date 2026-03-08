#!/bin/bash

# API testing script

API_URL="http://localhost:8080"

echo "Testing Order Processing System API..."

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s "$API_URL/health" | jq .

# Create a test order
echo -e "\n2. Creating a test order..."
ORDER_RESPONSE=$(curl -s -X POST "$API_URL/api/v1/orders" \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "customer-test-123",
    "currency": "USD",
    "items": [
      {
        "product_id": "product-test-456",
        "quantity": 3,
        "unit_price": 19.99
      },
      {
        "product_id": "product-test-789",
        "quantity": 1,
        "unit_price": 49.99
      }
    ]
  }')

echo "$ORDER_RESPONSE" | jq .
ORDER_ID=$(echo "$ORDER_RESPONSE" | jq -r '.data.id')

echo -e "\n3. Getting order by ID: $ORDER_ID"
curl -s "$API_URL/api/v1/orders/$ORDER_ID" | jq .

echo -e "\n4. Updating order status to PROCESSING..."
curl -s -X PUT "$API_URL/api/v1/orders/$ORDER_ID/status" \
  -H "Content-Type: application/json" \
  -d '{"status": "PROCESSING"}' | jq .

echo -e "\n5. Getting orders by customer..."
curl -s "$API_URL/api/v1/customers/customer-test-123/orders" | jq .

echo -e "\n6. Getting all orders..."
curl -s "$API_URL/api/v1/orders?page=1&page_size=10" | jq .

echo -e "\nAPI testing completed!"