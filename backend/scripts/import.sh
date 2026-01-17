#!/bin/bash

# Script để import dữ liệu MongoDB với UTF-8 encoding đúng
# Sử dụng: bash backend/scripts/import.sh

echo "🚀 Importing seed data to MongoDB..."

# Kiểm tra Docker container có đang chạy không
CONTAINER=$(docker ps --filter "name=stock-mongodb" --format "{{.Names}}")
if [ -z "$CONTAINER" ]; then
    echo "❌ MongoDB container không chạy. Vui lòng chạy: docker-compose up -d"
    exit 1
fi

# Copy file seed vào container để tránh encoding issues
echo "📋 Copying seed_data.js to container..."
docker cp backend/scripts/seed_data.js stock-mongodb:/tmp/seed_data.js

# Chạy seed script
echo "💾 Running seed script..."
docker exec stock-mongodb mongosh stock_db /tmp/seed_data.js

# Kiểm tra kết quả
echo ""
echo "✅ Checking data..."
docker exec stock-mongodb mongosh stock_db --eval "print('📊 Data counts:'); print('  - Sectors: ' + db.sectors.countDocuments()); print('  - Stocks: ' + db.stocks.countDocuments()); print('  - Companies: ' + db.companies.countDocuments()); print('  - Stock Prices: ' + db.stock_prices.countDocuments());"

echo ""
echo "🔍 Testing UTF-8 encoding..."
TEST_NAME=$(docker exec stock-mongodb mongosh stock_db --eval "db.sectors.findOne({code: 'banking'}).name" --quiet)
echo "  Banking sector name: $TEST_NAME"

if [[ "$TEST_NAME" == *"Ngân hàng"* ]]; then
    echo ""
    echo "✅ Import thành công! Encoding đúng."
else
    echo ""
    echo "⚠️  Warning: Có thể có vấn đề về encoding"
fi

echo ""
echo "🌐 Access the application at:"
echo "   Frontend: http://localhost:3000"
echo "   Backend: http://localhost:8080"
