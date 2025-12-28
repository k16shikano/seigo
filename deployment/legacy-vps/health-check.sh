#!/bin/bash
#
# Seigo Health Check Script
# Can be used with monitoring systems or as a cron job
#

set -e

# Configuration
ENDPOINT="${SEIGO_ENDPOINT:-http://127.0.0.1:8080}"
TIMEOUT=5
ALERT_EMAIL="${ALERT_EMAIL:-}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to send alert
send_alert() {
    local message="$1"

    if [ -n "$ALERT_EMAIL" ]; then
        echo "$message" | mail -s "Seigo Health Check Alert" "$ALERT_EMAIL"
    fi

    # Log to syslog
    logger -t seigo-health-check "$message"
}

# Function to check HTTP endpoint
check_http() {
    local url="$1"
    local response_code

    response_code=$(curl -s -o /dev/null -w "%{http_code}" --max-time "$TIMEOUT" "$url")
    echo "$response_code"
}

# Function to check database
check_database() {
    local db_path="${DB_PATH:-/opt/seigo/data/seigo.db}"

    if [ ! -f "$db_path" ]; then
        echo "error: database file not found"
        return 1
    fi

    if ! sqlite3 "$db_path" "PRAGMA integrity_check;" > /dev/null 2>&1; then
        echo "error: database integrity check failed"
        return 1
    fi

    echo "ok"
}

# Function to check service status (systemd)
check_service() {
    if command -v systemctl > /dev/null 2>&1; then
        if systemctl is-active --quiet seigo; then
            echo "running"
        else
            echo "stopped"
        fi
    else
        # Check if process is running
        if pgrep -f "seigo.*-db" > /dev/null; then
            echo "running"
        else
            echo "stopped"
        fi
    fi
}

# Function to check disk space
check_disk_space() {
    local data_dir="${DB_PATH:-/opt/seigo/data}"
    data_dir=$(dirname "$data_dir")

    local usage=$(df "$data_dir" | tail -1 | awk '{print $5}' | sed 's/%//')
    echo "$usage"
}

echo "================================================"
echo "Seigo Health Check - $(date)"
echo "================================================"
echo ""

# Overall status
overall_status="healthy"

# 1. Check HTTP endpoint
echo -n "HTTP Endpoint ($ENDPOINT): "
http_code=$(check_http "$ENDPOINT")
if [ "$http_code" = "200" ] || [ "$http_code" = "303" ]; then
    echo -e "${GREEN}OK${NC} (HTTP $http_code)"
else
    echo -e "${RED}FAILED${NC} (HTTP $http_code)"
    overall_status="unhealthy"
    send_alert "HTTP endpoint check failed: HTTP $http_code"
fi

# 2. Check service status
echo -n "Service Status: "
service_status=$(check_service)
if [ "$service_status" = "running" ]; then
    echo -e "${GREEN}Running${NC}"
else
    echo -e "${RED}Stopped${NC}"
    overall_status="unhealthy"
    send_alert "Seigo service is not running"
fi

# 3. Check database
if [ -n "$DB_PATH" ]; then
    echo -n "Database Integrity: "
    db_status=$(check_database)
    if [ "$db_status" = "ok" ]; then
        echo -e "${GREEN}OK${NC}"
    else
        echo -e "${RED}$db_status${NC}"
        overall_status="unhealthy"
        send_alert "Database check failed: $db_status"
    fi
fi

# 4. Check disk space
echo -n "Disk Usage: "
disk_usage=$(check_disk_space)
if [ "$disk_usage" -lt 80 ]; then
    echo -e "${GREEN}${disk_usage}%${NC}"
elif [ "$disk_usage" -lt 90 ]; then
    echo -e "${YELLOW}${disk_usage}% (warning)${NC}"
    send_alert "Disk usage is high: ${disk_usage}%"
else
    echo -e "${RED}${disk_usage}% (critical)${NC}"
    overall_status="unhealthy"
    send_alert "Disk usage is critical: ${disk_usage}%"
fi

# 5. Check recent logs for errors
if command -v journalctl > /dev/null 2>&1; then
    echo -n "Recent Errors (last hour): "
    error_count=$(journalctl -u seigo --since "1 hour ago" -p err --no-pager | grep -c "seigo" || echo "0")
    if [ "$error_count" -eq 0 ]; then
        echo -e "${GREEN}None${NC}"
    elif [ "$error_count" -lt 5 ]; then
        echo -e "${YELLOW}${error_count} errors${NC}"
    else
        echo -e "${RED}${error_count} errors${NC}"
        overall_status="unhealthy"
        send_alert "High error count in logs: ${error_count} errors in the last hour"
    fi
fi

# 6. Database size
if [ -n "$DB_PATH" ] && [ -f "$DB_PATH" ]; then
    db_size=$(du -h "$DB_PATH" | cut -f1)
    echo "Database Size: $db_size"
fi

# 7. Memory usage
if pgrep -f "seigo.*-db" > /dev/null; then
    mem_usage=$(ps aux | grep -E "seigo.*-db" | grep -v grep | awk '{print $4}')
    echo "Memory Usage: ${mem_usage}%"
fi

echo ""
echo "================================================"
echo -n "Overall Status: "
if [ "$overall_status" = "healthy" ]; then
    echo -e "${GREEN}HEALTHY${NC}"
    exit 0
else
    echo -e "${RED}UNHEALTHY${NC}"
    exit 1
fi
