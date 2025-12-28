#!/bin/bash
#
# Seigo Deployment Preparation Script
# This script helps prepare the production environment file
#

set -e

echo "================================================"
echo "Seigo - Production Deployment Preparation"
echo "================================================"
echo ""

# Check if .env already exists
if [ -f .env ]; then
    echo "⚠️  WARNING: .env file already exists"
    read -p "Do you want to overwrite it? (yes/no): " overwrite
    if [ "$overwrite" != "yes" ]; then
        echo "Exiting without changes."
        exit 0
    fi
    echo "Backing up existing .env to .env.backup"
    cp .env .env.backup
fi

echo "This script will help you create a production .env file."
echo ""

# Get GitHub OAuth credentials
echo "=== GitHub OAuth Configuration ==="
echo "You need to create a GitHub OAuth App first:"
echo "https://github.com/settings/developers"
echo ""

read -p "GitHub Client ID: " GITHUB_CLIENT_ID
read -p "GitHub Client Secret: " GITHUB_CLIENT_SECRET
read -p "Production domain (e.g., errata.example.com): " DOMAIN

# Generate HMAC key
echo ""
echo "=== Generating Secure Session Key ==="
SESSION_HMAC_KEY=$(openssl rand -hex 32)
echo "✓ Generated secure HMAC key"

# Get optional configurations
echo ""
echo "=== Optional Configuration ==="
read -p "Database path [/opt/seigo/data/seigo.db]: " DB_PATH
DB_PATH=${DB_PATH:-/opt/seigo/data/seigo.db}

read -p "Listen address [127.0.0.1:8080]: " LISTEN_ADDR
LISTEN_ADDR=${LISTEN_ADDR:-127.0.0.1:8080}

# Determine protocol
if [[ "$DOMAIN" == localhost* ]] || [[ "$DOMAIN" == 127.0.0.1* ]]; then
    PROTOCOL="http"
else
    PROTOCOL="https"
fi

GITHUB_REDIRECT_URL="${PROTOCOL}://${DOMAIN}/auth/callback"

# Create .env file
cat > .env << EOF
# GitHub OAuth Configuration
# Created: $(date)
GITHUB_CLIENT_ID=$GITHUB_CLIENT_ID
GITHUB_CLIENT_SECRET=$GITHUB_CLIENT_SECRET
GITHUB_REDIRECT_URL=$GITHUB_REDIRECT_URL

# Session Security
# WARNING: Keep this secret! Do not commit to version control!
SESSION_HMAC_KEY=$SESSION_HMAC_KEY

# Database Configuration
DB_PATH=$DB_PATH

# Server Configuration
LISTEN_ADDR=$LISTEN_ADDR
EOF

# Secure the file
chmod 600 .env

echo ""
echo "================================================"
echo "✓ Production .env file created successfully!"
echo "================================================"
echo ""
echo "Configuration summary:"
echo "  Domain: $DOMAIN"
echo "  OAuth Callback: $GITHUB_REDIRECT_URL"
echo "  Database: $DB_PATH"
echo "  Listen: $LISTEN_ADDR"
echo ""
echo "⚠️  IMPORTANT SECURITY NOTES:"
echo "  1. The .env file contains sensitive credentials"
echo "  2. Never commit .env to version control"
echo "  3. Keep SESSION_HMAC_KEY secret"
echo "  4. Set file permissions to 600 (done automatically)"
echo ""
echo "Next steps:"
echo "  1. Verify GitHub OAuth app callback URL matches: $GITHUB_REDIRECT_URL"
echo "  2. Copy .env to your production server"
echo "  3. Follow DEPLOY.md for complete deployment instructions"
echo ""
