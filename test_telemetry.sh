#!/bin/bash

BASE_URL="http://localhost:8080"

echo "=== Testing Drone Avoidance Gateway ==="
echo ""

echo "1. Health Check:"
curl -s "${BASE_URL}/health"
echo ""
echo ""

echo "2. Status Check:"
curl -s "${BASE_URL}/api/v1/status" | python3 -m json.tool
echo ""
echo ""

echo "3. Send Telemetry for Drone 001:"
curl -s -X POST "${BASE_URL}/api/v1/drone/telemetry" \
  -H "Content-Type: application/json" \
  -d '{
    "drone_id": "drone-001",
    "latitude": 39.9042,
    "longitude": 116.4074,
    "altitude": 100.0,
    "battery_pct": 85.5
  }' | python3 -m json.tool
echo ""
echo ""

echo "4. Send Telemetry for Drone 002 (safe distance):"
curl -s -X POST "${BASE_URL}/api/v1/drone/telemetry" \
  -H "Content-Type: application/json" \
  -d '{
    "drone_id": "drone-002",
    "latitude": 39.9043,
    "longitude": 116.4075,
    "altitude": 150.0,
    "battery_pct": 72.3
  }' | python3 -m json.tool
echo ""
echo ""

echo "5. Send Telemetry for Drone 003 (collision risk with drone-001):"
curl -s -X POST "${BASE_URL}/api/v1/drone/telemetry" \
  -H "Content-Type: application/json" \
  -d '{
    "drone_id": "drone-003",
    "latitude": 39.9042001,
    "longitude": 116.4074001,
    "altitude": 100.5,
    "battery_pct": 90.0
  }' | python3 -m json.tool
echo ""
echo ""

echo "6. Status After Telemetry:"
curl -s "${BASE_URL}/api/v1/status" | python3 -m json.tool
echo ""
echo ""

echo "7. Active Alerts:"
curl -s "${BASE_URL}/api/v1/alerts" | python3 -m json.tool
echo ""
