#!/bin/bash
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Iridium EXIF Cleaner End-to-End Test ===${NC}"

# Check if original file exists
if [ ! -f "all_three.original.jpg" ]; then
    echo -e "${RED}Error: all_three.original.jpg not found${NC}"
    echo "Please ensure the original test file exists"
    exit 1
fi

echo -e "${YELLOW}Step 1: Reset test file${NC}"
cp all_three.original.jpg all_three.jpg
echo "✓ Copied all_three.original.jpg → all_three.jpg"

echo -e "${YELLOW}Step 2: Build application${NC}"
make cli
echo "✓ CLI built successfully"

echo -e "${YELLOW}Step 3: Scan original file (before cleaning)${NC}"
echo "--- BEFORE CLEANING ---"
./build/iridium-exif-cleaner-cli all_three.jpg -dry

echo -e "\n${YELLOW}Step 4: Clean the file${NC}"
echo "--- CLEANING ---"
./build/iridium-exif-cleaner-cli all_three.jpg

echo -e "\n${YELLOW}Step 5: Scan cleaned file (after cleaning)${NC}"
echo "--- AFTER CLEANING ---"
./build/iridium-exif-cleaner-cli all_three.jpg -dry

echo -e "\n${YELLOW}Step 5b: Test double cleaning (should be no-op)${NC}"
echo "--- SECOND CLEAN ATTEMPT ---"
./build/iridium-exif-cleaner-cli all_three.jpg

echo -e "\n${YELLOW}Step 6: Verify file integrity${NC}"
if file all_three.jpg | grep -q "JPEG"; then
    echo -e "${GREEN}✓ File is still a valid JPEG${NC}"
else
    echo -e "${RED}✗ File appears corrupted${NC}"
    exit 1
fi

# Check file sizes
ORIGINAL_SIZE=$(stat -f%z all_three.original.jpg)
CLEANED_SIZE=$(stat -f%z all_three.jpg)
SIZE_DIFF=$((ORIGINAL_SIZE - CLEANED_SIZE))

echo "Original size: ${ORIGINAL_SIZE} bytes"
echo "Cleaned size:  ${CLEANED_SIZE} bytes"
echo "Reduction:     ${SIZE_DIFF} bytes"

if [ $SIZE_DIFF -gt 0 ]; then
    echo -e "${GREEN}✓ File size reduced (metadata removed)${NC}"
else
    echo -e "${YELLOW}⚠ File size unchanged (no metadata to remove or cleaning failed)${NC}"
fi

echo -e "\n${BLUE}=== Test Complete ===${NC}"