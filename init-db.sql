-- Database initialization script for Picotador (MySQL)
-- This runs automatically when the MySQL container starts

-- Create database if not exists
CREATE DATABASE IF NOT EXISTS picotador CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE picotador;

-- Grant permissions
CREATE USER IF NOT EXISTS 'picotador'@'%' IDENTIFIED BY 'picotador_password';
GRANT ALL PRIVILEGES ON picotador.* TO 'picotador'@'%';
FLUSH PRIVILEGES;

-- Create tables (the application will also create these, but this ensures they exist)
-- This is a backup - the Go application handles schema creation via database.InitSchema()