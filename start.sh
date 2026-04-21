#!/bin/bash

# LogSec Dashboard Startup Script

echo "🚀 Starting LogSec Dashboard..."
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Kill any existing processes
echo "Stopping any existing instances..."
pkill -f "astro dev" 2>/dev/null
pkill -f "./main" 2>/dev/null
sleep 1

# Start backend
echo ""
echo -e "${BLUE}Starting Backend...${NC}"
cd backend
JOURNALS_PATH=/Users/abel/Documents/LogSec/journals/journals PORT=3001 ./main &
BACKEND_PID=$!
cd ..

# Wait for backend to be ready
sleep 2

# Check if backend is running
if curl -s http://localhost:3001/api/health > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Backend running on http://localhost:3001${NC}"
else
    echo "❌ Backend failed to start"
    kill $BACKEND_PID 2>/dev/null
    exit 1
fi

# Start frontend
echo ""
echo -e "${BLUE}Starting Frontend...${NC}"
cd frontend
npm run dev &
FRONTEND_PID=$!
cd ..

# Wait for frontend to be ready
sleep 3

# Check if frontend is running
if curl -s http://localhost:4321 > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Frontend running on http://localhost:4321${NC}"
else
    echo "❌ Frontend failed to start"
    kill $BACKEND_PID 2>/dev/null
    kill $FRONTEND_PID 2>/dev/null
    exit 1
fi

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✨ LogSec Dashboard is ready!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "📊 Dashboard:  http://localhost:4321"
echo "🔧 Backend API: http://localhost:3001/api"
echo ""
echo "Press Ctrl+C to stop all services"
echo ""

# Wait for user interrupt
trap "echo ''; echo 'Stopping services...'; kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; exit 0" INT
wait
