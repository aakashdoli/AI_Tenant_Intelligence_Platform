#!/bin/bash

# Exit immediately if a command exits with a non-zero status.
set -e

echo "🚀 Starting setup for AI Tenant Intelligence Platform..."

# 1. Check for required tools
command -v docker >/dev/null 2>&1 || { echo >&2 "❌ Docker is required but not installed. Aborting."; exit 1; }
command -v docker-compose >/dev/null 2>&1 || { echo >&2 "❌ docker-compose is required but not installed. Aborting."; exit 1; }

# 2. Setup environment variables
if [ ! -f .env ]; then
    echo "📄 Creating .env from .env.example..."
    cp .env.example .env
    # Set default values if needed
    sed -i '' 's/NEXT_PUBLIC_API_URL=http:\/\/localhost\/api/NEXT_PUBLIC_API_URL=http:\/\/localhost\/api\/v1/' .env
else
    echo "✅ .env file already exists."
fi

# 3. Create necessary directories
echo "📁 Creating necessary directories..."
mkdir -p uploads data/postgres data/redis data/qdrant

# 4. Build and start containers
echo "🐳 Building and starting Docker containers..."
docker-compose up -d --build

echo "🎉 Setup complete! The application should be running at:"
echo "   - Frontend: http://localhost:80"
echo "   - API Docs: http://localhost:18080/docs"
echo "   - AI Service Docs: http://localhost:18000/docs"
echo ""
echo "Note: Make sure to update ANTHROPIC_API_KEY or OPENAI_API_KEY in your .env file."
