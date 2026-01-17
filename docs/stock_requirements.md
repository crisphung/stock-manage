# Tài liệu Yêu cầu Dự Án - Website Thông Tin Chứng Khoán

## 1. Tổng Quan Dự Án

### 1.1 Mục đích
Xây dựng website cho phép người dùng tra cứu và hiển thị thông tin chứng khoán thông qua biểu đồ trực quan.

### 1.2 Công nghệ
- **Backend**: Go (Golang)
- **Frontend**: HTML, CSS, JavaScript
- **Database**: PostgreSQL/MySQL (tùy chọn)
- **API**: RESTful API

---

## 2. Yêu Cầu Chức Năng

### 2.1 Chức năng tìm kiếm
#### 2.1.1 Tìm kiếm theo mã cổ phiếu
- Cho phép nhập mã cổ phiếu (VD: VNM, FPT, VCB)
- Hỗ trợ tìm kiếm không phân biệt hoa thường
- Auto-complete/suggestion khi nhập mã

#### 2.1.2 Tìm kiếm theo ngành
- Danh sách các ngành nghề (VD: Ngân hàng, Công nghệ, Bất động sản, Năng lượng)
- Hiển thị danh sách các mã cổ phiếu thuộc ngành đã chọn
- Cho phép lọc và sắp xếp kết quả

### 2.2 Hiển thị thông tin cổ phiếu
#### 2.2.1 Thông tin cơ bản
- Tên công ty
- Mã chứng khoán
- Sàn giao dịch (HOSE, HNX, UPCOM)
- Ngành nghề
- Giá hiện tại
- Thay đổi trong ngày (% và giá trị tuyệt đối)
- Khối lượng giao dịch
- Giá trị vốn hóa

#### 2.2.2 Biểu đồ giá
- **Loại biểu đồ**: Candlestick (nến Nhật) hoặc Line chart
- **Khung thời gian**: 
  - Intraday (trong ngày)
  - 1 tuần
  - 1 tháng
  - 3 tháng
  - 6 tháng
  - 1 năm
  - Tùy chỉnh (custom range)
- **Chỉ số kỹ thuật** (optional):
  - MA (Moving Average)
  - Volume bars
  - RSI, MACD (nếu có)

---

## 3. Yêu Cầu Kỹ Thuật

### 3.1 Backend (Go)
#### 3.1.1 Cấu trúc dự án
```
project/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handlers/
│   ├── models/
│   ├── services/
│   └── repository/
├── pkg/
│   └── utils/
├── api/
│   └── routes.go
├── config/
│   └── config.go
├── static/
│   ├── css/
│   ├── js/
│   └── images/
├── templates/
│   └── index.html
├── go.mod
├── go.sum
└── README.md
```

#### 3.1.2 API Endpoints
- `GET /api/stocks/search?q={query}` - Tìm kiếm mã cổ phiếu
- `GET /api/stocks/{symbol}` - Lấy thông tin chi tiết mã cổ phiếu
- `GET /api/stocks/{symbol}/history?from={date}&to={date}` - Lấy dữ liệu lịch sử
- `GET /api/sectors` - Lấy danh sách ngành
- `GET /api/sectors/{sector}/stocks` - Lấy danh sách cổ phiếu theo ngành

#### 3.1.3 Thư viện Go đề xuất
- **Router**: `gorilla/mux` hoặc `gin-gonic/gin`
- **Database**: `database/sql` + driver (pq cho PostgreSQL)
- **HTTP Client**: `net/http` (built-in)
- **JSON**: `encoding/json` (built-in)
- **Validation**: `go-playground/validator`
- **Caching**: `go-redis/redis` (optional)

### 3.2 Frontend
#### 3.2.1 Thư viện JavaScript
- **Chart Library**: Chart.js, Highcharts, hoặc TradingView Lightweight Charts
- **UI Framework**: Bootstrap hoặc Tailwind CSS (optional)
- **AJAX**: Fetch API hoặc Axios

#### 3.2.2 Tính năng UI/UX
- Responsive design (mobile-friendly)
- Loading state khi fetch data
- Error handling và hiển thị thông báo lỗi
- Dark mode (optional)

### 3.3 Nguồn dữ liệu
#### 3.3.1 API dữ liệu chứng khoán
- **Vietnam**: 
  - SSI API (iBoard)
  - VNDirect API
  - Cafef API (web scraping)
  - Vietstock API
- **Global**: 
  - Alpha Vantage
  - Yahoo Finance (unofficial)
  - Finnhub

#### 3.3.2 Caching strategy
- Cache dữ liệu giá trong ngày: 1-5 phút
- Cache dữ liệu lịch sử: 1 ngày
- Sử dụng Redis hoặc in-memory cache

---

## 4. Yêu Cầu Phi Chức Năng

### 4.1 Hiệu năng
- Thời gian response API < 200ms
- Tải trang đầu tiên < 2s
- Hỗ trợ tối thiểu 100 concurrent users

### 4.2 Bảo mật
- Rate limiting cho API
- Input validation và sanitization
- HTTPS (production)
- CORS configuration

### 4.3 Khả năng mở rộng
- Thiết kế modular, dễ thêm tính năng mới
- Separation of concerns (MVC pattern)
- Logging và monitoring
- Environment-based configuration

---

## 5. Giai Đoạn Phát Triển

### Phase 1: MVP (Minimum Viable Product)
- [ ] Setup project structure
- [ ] Tìm kiếm theo mã cổ phiếu
- [ ] Hiển thị thông tin cơ bản
- [ ] Biểu đồ giá đơn giản (line chart)
- [ ] Tích hợp 1 nguồn data API

### Phase 2: Enhanced Features
- [ ] Tìm kiếm theo ngành
- [ ] Biểu đồ nến (candlestick)
- [ ] Multiple timeframes
- [ ] Caching layer
- [ ] Responsive design

### Phase 3: Advanced Features
- [ ] Chỉ số kỹ thuật
- [ ] So sánh nhiều mã cổ phiếu
- [ ] Danh sách theo dõi (watchlist)
- [ ] Export data (CSV, PDF)
- [ ] User authentication (optional)

---

## 6. Testing Requirements

### 6.1 Unit Testing
- Test các functions xử lý business logic
- Test data models và validation
- Coverage tối thiểu: 70%

### 6.2 Integration Testing
- Test API endpoints
- Test database interactions
- Test external API calls

### 6.3 E2E Testing
- Test user flows chính
- Test responsive trên nhiều devices

---

## 7. Deployment

### 7.1 Development
- Docker container cho dev environment
- Hot reload với Air (Go)

### 7.2 Production
- Docker + Docker Compose
- Hoặc deploy lên VPS (DigitalOcean, Linode)
- Hoặc cloud platform (Google Cloud Run, AWS ECS)
- Nginx reverse proxy
- SSL certificate (Let's Encrypt)

---

## 8. Documentation

### 8.1 Code Documentation
- Comments cho functions và packages
- GoDoc format

### 8.2 API Documentation
- Swagger/OpenAPI specification
- Postman collection

### 8.3 User Guide
- Hướng dẫn sử dụng website
- FAQ section

---

## 9. Dependencies

### 9.1 Go Modules
```
github.com/gin-gonic/gin
github.com/lib/pq
github.com/joho/godotenv
github.com/go-playground/validator/v10
github.com/go-redis/redis/v8
```

### 9.2 Frontend Libraries
```
chart.js
bootstrap (optional)
axios
```

---

## 10. Milestones & Timeline

| Milestone | Duration | Deliverables |
|-----------|----------|--------------|
| Setup & Planning | 1 week | Project structure, tech stack finalized |
| Phase 1 - MVP | 2-3 weeks | Basic search, display, simple chart |
| Phase 2 - Enhancement | 2 weeks | Sector search, advanced charts, caching |
| Phase 3 - Advanced | 2 weeks | Technical indicators, comparisons |
| Testing & Bug Fixes | 1 week | All tests passing, bugs resolved |
| Deployment | 1 week | Production deployment, documentation |

**Total estimated time**: 8-10 weeks

---

## 11. Success Criteria

- [ ] Người dùng có thể tìm kiếm và xem thông tin cổ phiếu chính xác
- [ ] Biểu đồ hiển thị mượt mà, không lag
- [ ] API response time đạt yêu cầu
- [ ] Website responsive trên mobile/tablet
- [ ] Code coverage > 70%
- [ ] Zero critical bugs ở production