#!/bin/bash
# Repository Layer Quality Check Script
# Run this script to verify repository layer has no issues

set -e

echo "🔍 Repository Layer Quality Check"
echo "=================================="
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Track failures
FAILURES=0

# Function to check and report
check() {
    local name="$1"
    local command="$2"

    echo -n "Checking: $name... "

    if eval "$command" > /dev/null 2>&1; then
        echo -e "${GREEN}✅ PASS${NC}"
    else
        echo -e "${RED}❌ FAIL${NC}"
        FAILURES=$((FAILURES + 1))
    fi
}

# Function to check with output
check_output() {
    local name="$1"
    local command="$2"
    local expected="$3"

    echo -n "Checking: $name... "

    OUTPUT=$(eval "$command" 2>&1 || true)

    if [ -z "$OUTPUT" ] || [ "$OUTPUT" == "$expected" ]; then
        echo -e "${GREEN}✅ PASS${NC}"
    else
        echo -e "${RED}❌ FAIL${NC}"
        echo "  Output: $OUTPUT"
        FAILURES=$((FAILURES + 1))
    fi
}

echo "1️⃣  Build Tests"
echo "---------------"
check "Go build (all packages)" "go build ./..."
check "Go build (verbose)" "go build -v ./..."
echo ""

echo "2️⃣  Code Quality"
echo "---------------"
check "Go vet" "go vet ./..."
check "Go fmt check" "test -z \$(gofmt -l .)"
echo ""

echo "3️⃣  Cyclic Dependencies"
echo "----------------------"
check_output "No cyclic imports (postgres)" "go list -f '{{ join .Imports \"\n\" }}' ./internal/repository/database/postgres | grep 'template/internal/repository'" ""
check_output "No cyclic imports (redis)" "go list -f '{{ join .Imports \"\n\" }}' ./internal/repository/database/redis | grep 'template/internal/repository'" ""
check_output "No cyclic imports (mongodb)" "go list -f '{{ join .Imports \"\n\" }}' ./internal/repository/database/mongodb | grep 'template/internal/repository'" ""
check_output "No cyclic imports (redsync)" "go list -f '{{ join .Imports \"\n\" }}' ./internal/repository/database/redsync | grep 'template/internal/repository'" ""
echo ""

echo "4️⃣  Package Independence"
echo "-----------------------"
check_output "No pkg-to-pkg deps (customerrors)" "go list -f '{{ join .Imports \"\n\" }}' ./pkg/customerrors | grep 'template/pkg'" ""
check_output "No pkg-to-pkg deps (errkit)" "go list -f '{{ join .Imports \"\n\" }}' ./pkg/errkit | grep 'template/pkg'" ""
check_output "No pkg-to-pkg deps (logger)" "go list -f '{{ join .Imports \"\n\" }}' ./pkg/logger | grep 'template/pkg'" ""
check_output "No pkg-to-pkg deps (lifecycle)" "go list -f '{{ join .Imports \"\n\" }}' ./pkg/lifecycle | grep 'template/pkg'" ""
echo ""

echo "5️⃣  Repository Structure"
echo "----------------------"
check "interfaces.go exists" "test -f internal/repository/interfaces.go"
check "manager.go exists" "test -f internal/repository/manager.go"
check "postgres/postgres.go exists" "test -f internal/repository/database/postgres/postgres.go"
check "redis/redis.go exists" "test -f internal/repository/database/redis/redis.go"
check "mongodb/mongodb.go exists" "test -f internal/repository/database/mongodb/mongodb.go"
check "redsync/redsync.go exists" "test -f internal/repository/database/redsync/redsync.go"
echo ""

echo "6️⃣  Documentation"
echo "----------------"
check "ARCHITECTURE.md exists" "test -f internal/repository/ARCHITECTURE.md"
check "REPOSITORY_GUIDE.md exists" "test -f internal/repository/REPOSITORY_GUIDE.md"
check "redsync README exists" "test -f internal/repository/database/redsync/README.md"
check "example_usage.go exists" "test -f internal/repository/example_usage.go"
echo ""

echo "7️⃣  Test Compilation"
echo "-------------------"
check "Test compilation (no run)" "go test -run=^$ ./..."
echo ""

echo "8️⃣  Module Integrity"
echo "-------------------"
check "go.mod is valid" "go mod verify"
check "go.sum is up to date" "go mod tidy && git diff --exit-code go.sum"
echo ""

# Summary
echo ""
echo "=================================="
if [ $FAILURES -eq 0 ]; then
    echo -e "${GREEN}✅ All checks passed! Repository layer is clean.${NC}"
    exit 0
else
    echo -e "${RED}❌ $FAILURES check(s) failed. Please fix the issues above.${NC}"
    exit 1
fi
