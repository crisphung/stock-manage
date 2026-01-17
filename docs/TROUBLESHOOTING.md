# 🔧 Troubleshooting Guide

## Vấn đề về UTF-8 Encoding khi Import Dữ liệu

### Triệu chứng
- Tên tiếng Việt hiển thị sai: `Ng??n h??ng` thay vì `Ngân hàng`
- Font chữ bị vỡ trong frontend
- API trả về dữ liệu với ký tự lạ

### Nguyên nhân
Windows PowerShell mặc định không sử dụng UTF-8 encoding khi pipe dữ liệu qua Docker.

### Giải pháp

#### Cách 1: Sử dụng script tự động (Khuyến nghị)
```powershell
.\backend\scripts\import.ps1
```

#### Cách 2: Copy file vào container
```bash
# Copy seed file vào container
docker cp backend/scripts/seed_data.js stock-mongodb:/tmp/seed_data.js

# Chạy trực tiếp trong container
docker exec stock-mongodb mongosh stock_db /tmp/seed_data.js
```

#### Cách 3: Dùng PowerShell với UTF-8
```powershell
Get-Content backend/scripts/seed_data.js -Encoding UTF8 | docker exec -i stock-mongodb mongosh stock_db
```

### Kiểm tra encoding đã đúng
```bash
# Kiểm tra một sector
docker exec stock-mongodb mongosh stock_db --eval "db.sectors.findOne({code: 'banking'}).name"

# Kết quả đúng: "Ngân hàng"
# Kết quả sai: "Ng??n h??ng" hoặc "Ng?n h?ng"
```

### Xóa dữ liệu cũ và import lại
```bash
# Xóa toàn bộ dữ liệu
docker exec stock-mongodb mongosh stock_db --eval "db.sectors.deleteMany({}); db.stocks.deleteMany({}); db.companies.deleteMany({}); db.stock_prices.deleteMany({});"

# Import lại với cách đúng
docker cp backend/scripts/seed_data.js stock-mongodb:/tmp/seed_data.js
docker exec stock-mongodb mongosh stock_db /tmp/seed_data.js
```

---

## Biểu đồ không hiển thị

### Triệu chứng
- Component StockChart render nhưng không có data
- API `/stocks/{symbol}/history` trả về lỗi 500
- Console browser báo lỗi type assertion

### Nguyên nhân
MongoDB có thể trả về number types khác nhau (int32, int64, float32, float64) và Go strict về type assertion.

### Giải pháp
✅ Đã fix trong `mongo_repository.go` với helper functions:
- `toFloat64()` - Convert an toàn sang float64
- `toInt64()` - Convert an toàn sang int64

### Kiểm tra
```bash
# Test API history
curl "http://localhost:8080/api/stocks/VNM/history?from=2026-01-01&to=2026-01-18"

# Kết quả mong đợi: JSON array với data points
```

---

## Sector Filter không hoạt động

### Triệu chứng
- Click vào sector không hiển thị stocks
- Console báo lỗi 404 hoặc 500

### Nguyên nhân
Frontend component dùng `sector.id` nhưng MongoDB schema dùng `sector.code`.

### Giải pháp
✅ Đã fix trong `SectorFilter.jsx`:
```javascript
// Đúng
handleSectorClick(sector.code)

// Sai
handleSectorClick(sector.id)
```

### Kiểm tra
```bash
# Test API
curl "http://localhost:8080/api/sectors/banking/stocks"

# Kết quả mong đợi: JSON với stocks array
```

---

## Frontend không kết nối Backend

### Triệu chứng
- CORS errors trong console
- Network errors
- API calls fail

### Giải pháp
1. Kiểm tra backend đang chạy:
```bash
curl http://localhost:8080/api/health
```

2. Kiểm tra CORS config trong `main.go`:
```go
config.AllowOrigins = []string{"http://localhost:3000", "http://localhost:5173"}
```

3. Kiểm tra frontend `.env`:
```
VITE_API_URL=http://localhost:8080/api
```

4. Restart containers:
```bash
docker-compose restart backend frontend
```

---

## Container Build Failures

### Go Backend Build Errors
```bash
# Clean rebuild
docker-compose build --no-cache backend
docker-compose up -d backend
```

### Frontend Build Errors
```bash
# Clean node_modules
docker-compose build --no-cache frontend
docker-compose up -d frontend
```

---

## MongoDB Connection Issues

### Triệu chứng
- Backend báo lỗi connection refused
- Health check trả về mock data thay vì mongodb

### Giải pháp
1. Kiểm tra MongoDB container:
```bash
docker ps | grep mongo
```

2. Kiểm tra logs:
```bash
docker logs stock-mongodb
```

3. Kiểm tra backend `.env`:
```
USE_MONGODB=true
MONGO_URI=mongodb://stock-mongodb:27017
MONGO_DATABASE=stock_db
```

4. Restart với dependencies:
```bash
docker-compose down
docker-compose up -d
```

---

## Port Conflicts

### Triệu chứng
- Container không start
- Port already in use

### Giải pháp
```powershell
# Tìm process đang dùng port
netstat -ano | findstr :8080
netstat -ano | findstr :3000

# Kill process (thay PID)
Stop-Process -Id <PID> -Force
```

---

## Debug Tips

### Xem logs real-time
```bash
# Backend
docker logs -f stock-backend

# Frontend
docker logs -f stock-frontend

# MongoDB
docker logs -f stock-mongodb
```

### Kiểm tra container health
```bash
docker ps
docker inspect stock-backend | grep -A 10 Health
```

### Test API endpoints
```bash
# Health check
curl http://localhost:8080/api/health

# Sectors
curl http://localhost:8080/api/sectors

# Search stocks
curl "http://localhost:8080/api/stocks/search?q=VNM"

# Stock detail
curl http://localhost:8080/api/stocks/VNM

# Company info
curl http://localhost:8080/api/companies/VNM
```

### Truy cập MongoDB trực tiếp
```bash
docker exec -it stock-mongodb mongosh stock_db
```

Trong mongosh:
```javascript
// Xem collections
show collections

// Count documents
db.sectors.countDocuments()
db.stocks.countDocuments()
db.companies.countDocuments()
db.stock_prices.countDocuments()

// Query examples
db.sectors.find().pretty()
db.stocks.find({symbol: "VNM"}).pretty()
db.stock_prices.find({symbol: "VNM"}).limit(5).sort({date: -1})
```
