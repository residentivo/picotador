#!/bin/bash
# Setup script for Picotador
# This script helps set up the Google account, database, and configuration

set -e

echo "🎬 Picotador Setup Script"
echo "========================="
echo ""

# Generate random password for Google account
generate_password() {
    openssl rand -base64 32 | tr -d "=+/" | cut -c1-25
}

# Check if config.yaml exists
CONFIG_FILE="configs/config.yaml"
EXAMPLE_CONFIG="configs/config.yaml.example"

if [ ! -f "$CONFIG_FILE" ]; then
    echo "📋 Creating config.yaml from example..."
    cp "$EXAMPLE_CONFIG" "$CONFIG_FILE"
    echo "✅ config.yaml created"
else
    echo "ℹ️  config.yaml already exists"
fi

# Generate Google account password
echo ""
echo "🔐 Generating Google account password..."
GOOGLE_PASSWORD=$(generate_password)
echo "Generated password: $GOOGLE_PASSWORD"

# Save password to non-git file
PASSWORD_FILE="configs/.google_password"
echo "$GOOGLE_PASSWORD" > "$PASSWORD_FILE"
chmod 600 "$PASSWORD_FILE"
echo "✅ Password saved to $PASSWORD_FILE (not tracked by git)"

# Update config.yaml with generated password
if [[ "$OSTYPE" == "darwin"* ]]; then
    sed -i '' "s/your_db_password/$GOOGLE_PASSWORD/" "$CONFIG_FILE"
else
    sed -i "s/your_db_password/$GOOGLE_PASSWORD/" "$CONFIG_FILE"
fi

echo ""
echo "📝 Next steps:"
echo "1. Edit configs/config.yaml with your actual values:"
echo "   - Database connection details"
echo "   - Google OAuth credentials (client_id, client_secret)"
echo "   - YouTube API key"
echo "   - Channel IDs to monitor (comma-separated)"
echo ""

echo "2. Set up MySQL database:"
echo "   CREATE DATABASE picotador CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
echo "   CREATE USER 'picotador'@'%' IDENTIFIED BY '$GOOGLE_PASSWORD';"
echo "   GRANT ALL PRIVILEGES ON picotador.* TO 'picotador'@'%';"
echo "   FLUSH PRIVILEGES;"
echo ""

echo "3. Set up Google Cloud project:"
echo "   - Create project at console.cloud.google.com"
echo "   - Enable YouTube Data API v3"
echo "   - Create OAuth 2.0 credentials"
echo "   - Add authorized redirect URI: http://localhost:8080/auth/callback"
echo ""

echo "4. Run the application:"
echo "   go run cmd/picotador/main.go"
echo ""

echo "5. Authenticate with Google:"
echo "   Visit: http://localhost:8080/auth (will be implemented)"
echo ""

echo "🔑 Your Google account password: $GOOGLE_PASSWORD"
echo "   (Saved in configs/.google_password)"