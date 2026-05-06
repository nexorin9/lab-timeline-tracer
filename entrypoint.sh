#!/bin/sh
set -e

echo "Starting Lab Timeline Tracer Server..."
echo "Database path: ${DATABASE_PATH:-/app/data/lab_trace.db}"

# Wait for database to be ready
if [ ! -f "$DATABASE_PATH" ]; then
    echo "Database not found at $DATABASE_PATH"
    echo "Please ensure the database is mounted or initialize it first"
fi

# Execute the server
exec ./server