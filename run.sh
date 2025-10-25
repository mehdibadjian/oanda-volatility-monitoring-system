#!/bin/bash

# Quick start script for the Agentic Volatility System

echo "🤖 Starting Pure Go Agentic Volatility System..."
echo ""

# Check if .env exists
if [ ! -f .env ]; then
    echo "❌ Error: .env file not found"
    echo "Please copy .env.example to .env and configure your OANDA credentials"
    echo ""
    echo "  cp .env.example .env"
    echo "  # Then edit .env with your API key and account ID"
    exit 1
fi

# Check if OANDA_API_KEY is set
source .env
if [ -z "$OANDA_API_KEY" ] || [ "$OANDA_API_KEY" = "your_api_key_here" ]; then
    echo "❌ Error: OANDA_API_KEY not configured in .env"
    echo "Please edit .env and set your OANDA API key"
    exit 1
fi

if [ -z "$OANDA_ACCOUNT_ID" ] || [ "$OANDA_ACCOUNT_ID" = "your_account_id_here" ]; then
    echo "❌ Error: OANDA_ACCOUNT_ID not configured in .env"
    echo "Please edit .env and set your OANDA account ID"
    exit 1
fi

echo "✅ Configuration validated"
echo ""

# Build the application
echo "🔨 Building application..."
go build -o volatility-system || {
    echo "❌ Build failed"
    exit 1
}

echo "✅ Build successful"
echo ""

# Run the application
echo "🚀 Launching system..."
echo ""
./volatility-system
