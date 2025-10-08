#!/bin/bash
set -e

# PostgreSQL initialization script
# This runs automatically when the database container first starts
# It creates both the main database and the test database

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    -- Create test database if it doesn't exist
    SELECT 'CREATE DATABASE ticket_booking_test'
    WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'ticket_booking_test')\gexec
    
    -- Grant privileges
    GRANT ALL PRIVILEGES ON DATABASE ticket_booking TO $POSTGRES_USER;
    GRANT ALL PRIVILEGES ON DATABASE ticket_booking_test TO $POSTGRES_USER;
EOSQL

echo "✅ Databases created successfully:"
echo "   - ticket_booking (main)"
echo "   - ticket_booking_test (for unit tests)"

