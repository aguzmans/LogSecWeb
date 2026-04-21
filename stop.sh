#!/bin/bash

# LogSec Dashboard Stop Script

echo "🛑 Stopping LogSec Dashboard..."

# Kill processes
pkill -f "astro dev"
pkill -f "./main"
pkill -f "logsec-backend"

sleep 1

echo "✓ All services stopped"
