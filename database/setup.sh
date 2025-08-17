#!/bin/bash

# Database setup script for Kelontong API
# Make sure PostgreSQL is running before executing this script

DB_NAME="kelontong_db"
DB_USER="postgres"
DB_HOST="localhost"
DB_PORT="5432"

echo "Setting up Kelontong database..."

# Create database if it doesn't exist
echo "Creating database $DB_NAME..."
createdb -h $DB_HOST -p $DB_PORT -U $DB_USER $DB_NAME 2>/dev/null || echo "Database $DB_NAME already exists"

# Run schema
echo "Creating tables and indexes..."
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f schema.sql

# Run seed data
echo "Inserting sample data..."
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f users_seed.sql
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f categories_seed.sql
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f seed.sql
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f payments_seed.sql

echo "Database setup completed!"
echo "You can now run the application with: go run cmd/main.go"