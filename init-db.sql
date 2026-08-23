-- Database initialization script for Picotador
-- This runs automatically when the PostgreSQL container starts

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create tables (the application will also create these, but this ensures they exist)
-- This is a backup - the Go application handles schema creation via database.InitSchema()

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE picotador TO picotador;
GRANT ALL ON SCHEMA public TO picotador;