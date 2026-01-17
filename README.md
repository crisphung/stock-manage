# 📈 Stock Information Website

Website tra cứu thông tin chứng khoán Việt Nam với backend Go và frontend React.

## 🌟 Tính năng

- ✅ Tìm kiếm cổ phiếu theo mã chứng khoán
- ✅ Tìm kiếm theo ngành nghề
- ✅ Hiển thị thông tin chi tiết cổ phiếu
- ✅ Biểu đồ giá lịch sử với nhiều khung thời gian
- ✅ Giao diện responsive, thân thiện với mobile
- ✅ Tích hợp MarketStack API cho dữ liệu real-time (US stocks)
- ✅ Automatic fallback khi API fail

## 🏗️ Kiến trúc

```
stock/
├── backend/          # Go backend API
│   ├── cmd/
│   │   └── server/
│   ├── internal/
│   │   ├── handlers/
│   │   ├── models/
│   │   ├── services/
│   │   └── repository/
│   ├── go.mod
│   └── Dockerfile
├── frontend/         # React frontend
│   ├── src/
│   │   ├── components/
│   │   ├── services/
│   │   ├── App.jsx
│   │   └── main.jsx
│   ├── package.json
│   └── Dockerfile
└── docker-compose.yml
```

## 🛠️ Công nghệ sử dụng

### Backend
- **Go 1.21+**
- **Gin** - Web framework
- **MongoDB** - NoSQL database
- **CORS middleware**
- RESTful API architecture

### Frontend
- **React 18**
- **Vite** - Build tool
- **Chart.js** - Biểu đồ
- **Axios** - HTTP client
- CSS modules

### Database
- **MongoDB 7.0** - NoSQL cho dữ liệu cổ phiếu & công ty
- Collections: stocks, companies, stock_prices, sectors, trading_sessions

## 🚀 Cài đặt và Chạy

### Yêu cầu
- Go 1.21+
- Node.js 18+
- npm hoặc yarn
- Docker (tùy chọn)

### Chạy với Docker Compose (Khuyến nghị)

```bash
# Clone repository
git clone <repository-url>
cd stock

# Build và chạy (bao gồm MongoDB, Backend, Frontend)
docker-compose up -d

# Seed dữ liệu mẫu vào MongoDB
docker exec -i stock-mongodb mongosh stock_db < backend/scripts/seed_data.js

# Truy cập ứng dụng
# Frontend: http://localhost:3000
# Backend API: http://localhost:8080
# MongoDB: localhost:27017
```MongoDB (cần cài đặt MongoDB trước)

```bash
# Khởi động MongoDB
mongod --dbpath C:\data\db

# Hoặc dùng MongoDB service trên Windows
net start MongoDB

# Import dữ liệu mẫu
mongosh stock_db < backend/scripts/seed_data.js
```

#### Backend

```bash
cd backend

# Cài đặt dependencies
go mod download

# Copy file cấu hình
copy .env.example .env

# Chỉnh sửa .env để bật MongoDB
# USE_MONGODB=true
# MONGO_URI=mongodb://localhost:27017
# MONGO_DATABASE=stock_db
go mod download

# Copy file cấu hình
copy .env.example .env

# Chạy server
go run cmd/server/main.go

# Server sẽ chạy tại http://localhost:8080
```

#### Frontend

```bash
cd frontend

# Cài đặt dependencies
npm install

# Copy file cấu hình
copy .env.example .env

# Chạy development server
npm run dev

# Frontend sẽ chạy tại http://localhost:3000
```

## 📚 API Endpoints

### Stocks
- `GET /api/stocks/search?q={query}` - Tìm kiếm cổ phiếu (SSI API hoặc MongoDB)
- `GET /api/stocks/{symbol}` - Chi tiết cổ phiếu (SSI API hoặc MongoDB)
- `GET /api/stocks/{symbol}/history?from={date}&to={date}` - Lịch sử giá (SSI API hoặc MongoDB)

### Companies
- `GET /api/companies/{symbol}` - Thông tin công ty

### Sectors
- `GET /api/sectors` - Danh sách ngành
- `GET /api/sectors/{sector}/stocks` - Cổ phiếu theo ngành

### Health
- `GET /api/health` - Kiểm tra trạng thái server và data source

## 📖 Sử dụng

### Tìm kiếm theo mã cổ phiếu
1. Chọn tab "Tìm theo mã CK"
2. Nhập mã cổ phiếu (VD: VNM, FPT, VCB)
3. Chọn từ danh sách gợi ý
4. Xem thông tin chi tiết và biểu đồ

# MongoDB Configuration
USE_MONGODB=false              # true để dùng MongoDB, false để dùng mock data
MONGO_URI=mongodb://localhost:27017
MONGO_DATABASE=stock_db

# Hoặc dùng MongoDB Atlas (cloud)
# MONGO_URI=mongodb+srv://username:password@cluster.mongodb.net
```

### Frontend (.env)
```env
VITE_API_URL=http://localhost:8080/api
```

## 📊 Database Design

Xem chi tiết thiết kế database tại [docs/database_design.md](docs/database_design.md)

### Collections:
- **stocks** - Thông tin cổ phiếu cơ bản và giá hiện tại
- **companies** - Thông tin công ty chi tiết
- **stock_prices** - Dữ liệu giá lịch sử theo ngày
- **sectors** - Danh mục ngành nghề
- **trading_sessions** - Thông tin phiên giao dịch

### Import dữ liệu mẫu:

**⚠️ Lưu ý về UTF-8 Encoding:**
Khi import dữ liệu tiếng Việt trên Windows PowerShell, cần copy file vào container để tránh lỗi encoding.

```bash
# Cách đúng: Copy file vào container và chạy (Khuyến nghị)
docker cp backend/scripts/seed_data.js stock-mongodb:/tmp/seed_data.js
docker exec stock-mongodb mongosh stock_db /tmp/seed_data.js

# Hoặc dùng PowerShell với UTF-8 encoding
Get-Content backend/scripts/seed_data.js -Encoding UTF8 | docker exec -i stock-mongodb mongosh stock_db

# Linux/Mac (không có vấn đề encoding)
docker exec -i stock-mongodb mongosh stock_db < backend/scripts/seed_data.js
```

**Kiểm tra dữ liệu đã import đúng:**
```bash
# Kiểm tra sectors có hiển thị tiếng Việt đúng không
docker exec stock-mongodb mongosh stock_db --eval "db.sectors.findOne({code: 'banking'}).name"
# Kết quả mong đợi: "Ngân hàng" (không phải "Ng??n h??ng")

# Kiểm tra số lượng records
docker exec stock-mongodb mongosh stock_db --eval "print('Sectors: ' + db.sectors.countDocuments() + ', Stocks: ' + db.stocks.countDocuments() + ', Companies: ' + db.companies.countDocuments() + ', Prices: ' + db.stock_prices.countDocuments())"
```

### Xem biểu đồ
- Chọn khung thời gian: 1W, 1M, 3M, 6M, 1Y
- Hover để xem chi tiết giá từng ngày
- Xem giá mở cửa, cao, thấp, đóng cửa và khối lượng

## 🔧 Cấu hình

### Backend (.env)
```env
PORT=8080
GIN_MODE=debug

# MongoDB Configuration
USE_MONGODB=true
MONGO_URI=mongodb://localhost:27017
MONGO_DATABASE=stock_db

# SSI iBoard API (Real-time data)
USE_SSI_API=false
# Set to true to enable real-time data from SSI iBoard
```

### Frontend (.env)
```env
VITE_API_URL=http://localhost:8080/api
```

## 🌐 MarketStack API Integration

Ứng dụng hỗ trợ lấy dữ liệu real-time từ MarketStack API (US stocks).

### Setup API Key

1. Đăng ký tài khoản miễn phí tại [MarketStack](https://marketstack.com/signup/free)
2. Copy API key từ dashboard
3. Thêm vào `.env` file:

```bash
MARKETSTACK_API_KEY=your_api_key_here
```

### Enable MarketStack API

**Docker Compose:**
```bash
# Edit .env file in project root
MARKETSTACK_API_KEY=your_api_key_here

# Edit docker-compose.yml
environment:
  - USE_MARKETSTACK_API=true
  - MARKETSTACK_API_KEY=${MARKETSTACK_API_KEY}

# Restart
docker-compose up -d backend
```

**Local Development:**
```bash
# Edit backend/.env
USE_MARKETSTACK_API=true
MARKETSTACK_API_KEY=your_api_key_here

# Run server
cd backend
go run cmd/server/main.go
```

### Data Flow

1. **MarketStack API Enabled** (`USE_MARKETSTACK_API=true`):
   - Primary: Fetch real-time data from MarketStack (US stocks only)
   - Fallback: If MarketStack fails, use MongoDB data
   - Best for production with real-time US stock data

2. **MongoDB Only** (`USE_MARKETSTACK_API=false`):
   - Use cached/seeded MongoDB data only
   - No external API calls
   - Best for development/testing

### Check Data Source

```bash
curl http://localhost:8080/api/health

# Response:
# {"status":"ok","dataSource":"marketstack-api+mongodb"}  # MarketStack enabled
# {"status":"ok","dataSource":"mongodb"}                  # MongoDB only
# {"status":"ok","dataSource":"mock"}                     # Mock data
```

### Supported Stocks

MarketStack **free tier** supports:
- ✅ US stocks (NYSE, NASDAQ, AMEX)
- ✅ 100 API requests/month
- ✅ Real-time and historical data
- ❌ Vietnamese stocks (VN-INDEX) not supported

For Vietnamese stocks, use MongoDB with seeded data.

📖 **Note:** Free tier có giới hạn 100 requests/tháng. Sử dụng MongoDB fallback để tiết kiệm API calls.

## 📦 Build Production

### Backend
```bash
cd backend
go build -o main cmd/server/main.go
./main
```

### Frontend
```bash
cd frontend
npm run build
# Files được tạo trong thư mục dist/
```

## 🧪 Testing

### Backend
```bash
cd backend
go test ./...
```

### Frontend
```bash
cd fronMarketStack API** - Real-time US stock data (set `USE_MARKETSTACK_API=true` + API key)
  2. **MongoDB** - Cached/seeded data (set `USE_MONGODB=true`)
  3. **Mock data** - For development (set cả 2 = false)

### Tính năng sắp có
- [x] Tích hợp MarketStack API
- [ ] Support Vietnamese stocks API (VNDirect/Cafef)
### Backend không kết nối được
- Kiểm tra port 8080 có bị chiếm không
- Xem logs: `docker-compose logs backend`
- Kiểm tra file `.env` đã được tạo chưa

### Frontend không load được data
- Kiểm tra backend đã chạy chưa
- Kiểm tra CORS settings trong backend
- Mở Developer Console để xem lỗi
- Kiểm tra `VITE_API_URL` trong `.env`

### CORS Error
- Đảm bảo frontend origin được thêm vào CORS config trong `main.go`
- Restart backend sau khi thay đổi CORS config

## 📝 Ghi chú

### Dữ liệu hiện tại
- Backend hỗ trợ **3 chế độ data source**:
  1. **SSI iBoard API** - Real-time data từ SSI (set `USE_SSI_API=true`)
  2. **MongoDB** - Cached/seeded data (set `USE_MONGODB=true`)
  3. **Mock data** - For development (set cả 2 = false)

### Tính năng sắp có
- [x] Tích hợp SSI iBoard API
- [ ] Caching layer với Redis
- [ ] Thêm chỉ số kỹ thuật (MA, RSI, MACD)
- [ ] Watchlist cá nhân
- [ ] So sánh nhiều mã cổ phiếu
- [ ] Export dữ liệu (CSV, PDF)
- [ ] Dark mode
- [ ] User authentication
- [ ] WebSocket cho real-time updates

## 🤝 Đóng góp

Contributions, issues và feature requests đều được chào đón!

## 📄 License

MIT License

## 👥 Tác giả

Dự án được tạo dựa trên requirements document.

---

**Documentation:**
- [MarketStack API Integration](docs/MARKETSTACKe_design.md)
- [SSI API Integration](docs/SSI_API_INTEGRATION.md)
- [Troubleshooting Guide](docs/TROUBLESHOOTING.md)
