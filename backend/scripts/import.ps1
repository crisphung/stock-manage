# Script để import dữ liệu MongoDB với UTF-8 encoding đúng trên Windows
# Sử dụng: .\backend\scripts\import.ps1

Write-Host "🚀 Importing seed data to MongoDB..." -ForegroundColor Cyan

# Kiểm tra Docker container có đang chạy không
$container = docker ps --filter "name=stock-mongodb" --format "{{.Names}}"
if (-not $container) {
    Write-Host "❌ MongoDB container không chạy. Vui lòng chạy: docker-compose up -d" -ForegroundColor Red
    exit 1
}

# Copy file seed vào container để tránh encoding issues
Write-Host "📋 Copying seed_data.js to container..." -ForegroundColor Yellow
docker cp backend/scripts/seed_data.js stock-mongodb:/tmp/seed_data.js

# Chạy seed script
Write-Host "💾 Running seed script..." -ForegroundColor Yellow
docker exec stock-mongodb mongosh stock_db /tmp/seed_data.js

# Kiểm tra kết quả
Write-Host "`n✅ Checking data..." -ForegroundColor Green
docker exec stock-mongodb mongosh stock_db --eval "print('📊 Data counts:'); print('  - Sectors: ' + db.sectors.countDocuments()); print('  - Stocks: ' + db.stocks.countDocuments()); print('  - Companies: ' + db.companies.countDocuments()); print('  - Stock Prices: ' + db.stock_prices.countDocuments());"

Write-Host "`n🔍 Testing UTF-8 encoding..." -ForegroundColor Green
$testName = docker exec stock-mongodb mongosh stock_db --eval "db.sectors.findOne({code: 'banking'}).name" --quiet
Write-Host "  Banking sector name: $testName" -ForegroundColor Cyan

if ($testName -match "Ngân hàng") {
    Write-Host "`n✅ Import thành công! Encoding đúng." -ForegroundColor Green
} else {
    Write-Host "`n⚠️  Warning: Có thể có vấn đề về encoding" -ForegroundColor Yellow
}

Write-Host "`n🌐 Access the application at:" -ForegroundColor Cyan
Write-Host "   Frontend: http://localhost:3000" -ForegroundColor White
Write-Host "   Backend: http://localhost:8080" -ForegroundColor White
