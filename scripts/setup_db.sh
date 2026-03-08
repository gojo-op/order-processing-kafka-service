#!/bin/bash

# Database setup script
set -e

echo "Setting up database..."

# Create database if it doesn't exist
psql -U postgres -c "CREATE DATABASE order_processing;" || true

# Run migrations
echo "Running migrations..."
psql -U postgres -d order_processing -f migrations/001_initial_schema.up.sql

echo "Database setup complete!"