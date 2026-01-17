# Tính năng Thông tin Công ty

## Tổng quan

Tính năng này cho phép người dùng xem thông tin chi tiết về công ty niêm yết, bao gồm thông tin cơ bản, thông tin liên hệ, sàn giao dịch, và các dữ liệu tài chính quan trọng.

## API Endpoint

### GET /api/companies/:symbol

Lấy thông tin chi tiết về công ty theo mã chứng khoán.

**URL:** `http://localhost:8080/api/companies/:symbol`

**Method:** `GET`

**URL Parameters:**
- `symbol` (required): Mã chứng khoán (ví dụ: AAPL, MSFT, GOOGL)

**Response:**

```json
{
  "symbol": "AAPL",
  "companyName": "Apple Inc",
  "exchange": "NASDAQ - ALL MARKETS",
  "country": "US",
  "currency": "USD",
  "marketCap": 0,
  "sector": "Technology",
  "industry": "Consumer Electronics",
  "website": "https://www.apple.com",
  "description": "Apple Inc. designs, manufactures, and markets smartphones...",
  "ceo": "Tim Cook",
  "employees": 164000,
  "founded": "1976",
  "exchangeInfo": {
    "name": "NASDAQ - ALL MARKETS",
    "acronym": "NASDAQ",
    "mic": "XNAS",
    "country": "US",
    "city": "NEW YORK",
    "website": "WWW.NASDAQ.COM"
  },
  "contact": {
    "address": "One Apple Park Way",
    "city": "Cupertino",
    "state": "CA",
    "zip": "95014",
    "phone": "+1 408-996-1010",
    "website": "https://www.apple.com"
  }
}
```

## Nguồn Dữ liệu

### MarketStack API (Primary)

Hệ thống sử dụng MarketStack API endpoint `/tickers/{symbol}` để lấy thông tin công ty từ MarketStack.

**Ưu điểm:**
- Dữ liệu cập nhật từ thị trường quốc tế
- Thông tin chính xác về sàn giao dịch
- Hỗ trợ cổ phiếu US (NYSE, NASDAQ, AMEX)

**Hạn chế của Free Tier:**
- Không có thông tin chi tiết về CEO, nhân viên, mô tả công ty
- Không có dữ liệu tài chính (revenue, profit, assets)
- Giới hạn số lượng API calls (100/tháng)

### MongoDB (Fallback)

Khi MarketStack API không khả dụng hoặc không tìm thấy dữ liệu, hệ thống tự động fallback sang MongoDB repository để lấy dữ liệu từ database nội bộ.

**Ưu điểm:**
- Dữ liệu đầy đủ hơn cho cổ phiếu Việt Nam
- Không giới hạn số lượng truy vấn
- Thông tin tài chính chi tiết
- Danh sách cổ đông lớn và ban lãnh đạo

## Frontend Implementation

### Component Structure

```
StockDetail.jsx
  ├── Tab "Giá cổ phiếu" → StockChart.jsx
  └── Tab "Thông tin công ty" → CompanyInfo.jsx
```

### CompanyInfo Component

Component này được thiết kế để hiển thị thông tin công ty từ cả MarketStack API và MongoDB, tự động điều chỉnh UI dựa trên dữ liệu có sẵn.

**Các section hiển thị:**

1. **Company Header**
   - Logo công ty (nếu có)
   - Tên công ty (tiếng Việt và tiếng Anh)
   - Mã chứng khoán

2. **Giới thiệu**
   - Mô tả về công ty
   - Lĩnh vực hoạt động

3. **Thông tin cơ bản**
   - Mã chứng khoán
   - Sàn giao dịch
   - Quốc gia
   - Tiền tệ
   - Ngành/Lĩnh vực
   - CEO
   - Số nhân viên
   - Vốn hóa thị trường
   - Ngày thành lập

4. **Thông tin liên hệ**
   - Địa chỉ
   - Điện thoại
   - Fax
   - Email
   - Website
   - Thông tin sàn giao dịch

5. **Thông tin vốn** (chỉ từ MongoDB)
   - Vốn điều lệ
   - Tổng số cổ phiếu
   - Cổ phiếu lưu hành
   - Mệnh giá

6. **Ban lãnh đạo** (chỉ từ MongoDB)
   - Danh sách cán bộ quản lý
   - Số cổ phiếu nắm giữ

7. **Cổ đông lớn** (chỉ từ MongoDB)
   - Danh sách cổ đông chính
   - Tỷ lệ sở hữu

8. **Tóm tắt tài chính** (chỉ từ MongoDB)
   - Doanh thu
   - Lợi nhuận
   - Tổng tài sản
   - Vốn chủ sở hữu

## Cách sử dụng

### 1. Trên giao diện web

1. Tìm kiếm mã chứng khoán (ví dụ: AAPL)
2. Click vào kết quả tìm kiếm
3. Click tab "🏢 Thông tin công ty"
4. Xem thông tin chi tiết

### 2. Qua API

```bash
# Lấy thông tin công ty Apple
curl http://localhost:8080/api/companies/AAPL

# Lấy thông tin công ty Microsoft
curl http://localhost:8080/api/companies/MSFT

# Lấy thông tin công ty Google
curl http://localhost:8080/api/companies/GOOGL
```

### 3. PowerShell

```powershell
# Lấy và format JSON
Invoke-WebRequest -Uri "http://localhost:8080/api/companies/AAPL" `
  -UseBasicParsing | 
  Select-Object -ExpandProperty Content | 
  ConvertFrom-Json | 
  Format-List

# Chỉ lấy tên và sàn giao dịch
Invoke-WebRequest -Uri "http://localhost:8080/api/companies/AAPL" `
  -UseBasicParsing | 
  Select-Object -ExpandProperty Content | 
  ConvertFrom-Json | 
  Select-Object companyName, exchange
```

## Backend Architecture

### Flow Chart

```
User Request
    ↓
StockHandler.GetCompanyInfo()
    ↓
MarketStackStockService.GetCompanyInfo()
    ↓
    ├─→ [MarketStack API] marketStackClient.GetCompanyProfile()
    |       ↓
    |   [Success] → Convert to internal format → Return
    |       ↓
    |   [Error] → Log error
    |
    └─→ [Fallback] repository.GetCompanyInfo()
            ↓
        Return data from MongoDB
```

### Key Files

1. **backend/internal/external/marketstack_client.go**
   - `CompanyProfile` struct
   - `GetCompanyProfile()` method
   - HTTP request to MarketStack `/tickers/{symbol}`

2. **backend/internal/services/marketstack_stock_service.go**
   - `GetCompanyInfo()` method
   - MarketStack → MongoDB fallback logic
   - Data format conversion

3. **backend/cmd/server/main.go**
   - Route: `GET /api/companies/:symbol`
   - Handler: `stockHandler.GetCompanyInfo`

4. **frontend/src/components/CompanyInfo.jsx**
   - UI component
   - Conditional rendering based on data availability
   - Format numbers and currency

## Error Handling

### Backend

```go
// Try MarketStack first
if s.useMarketStack {
    profile, err := s.marketStackClient.GetCompanyProfile(symbol)
    if err == nil && profile != nil {
        return convertedData, nil
    }
    log.Printf("MarketStack API error for company %s, falling back to repository: %v", symbol, err)
}

// Fallback to MongoDB
return s.repository.GetCompanyInfo(symbol)
```

### Frontend

```jsx
try {
  const data = await stockAPI.getCompanyInfo(symbol)
  setCompany(data)
} catch (err) {
  setError('Không thể tải thông tin công ty')
  console.error('Company info error:', err)
}
```

## Testing

### 1. Test Backend API

```bash
# Health check
curl http://localhost:8080/api/health

# Test với cổ phiếu US
curl http://localhost:8080/api/companies/AAPL
curl http://localhost:8080/api/companies/MSFT
curl http://localhost:8080/api/companies/TSLA

# Test với cổ phiếu VN (sẽ dùng MongoDB)
curl http://localhost:8080/api/companies/VCB
```

### 2. Test Frontend UI

1. Mở http://localhost:3001
2. Tìm kiếm "AAPL"
3. Click vào kết quả
4. Click tab "Thông tin công ty"
5. Kiểm tra:
   - Tên công ty hiển thị đúng
   - Sàn giao dịch hiển thị
   - Website có link đúng
   - Layout responsive trên mobile

### 3. Test Fallback Mechanism

```bash
# Tắt MarketStack API (trong .env)
USE_MARKETSTACK_API=false

# Restart backend
docker compose restart backend

# Test lại - nên lấy data từ MongoDB
curl http://localhost:8080/api/companies/VCB
```

## Optimization

### API Usage

MarketStack free tier có giới hạn 100 requests/tháng:

- **Company info:** 1 request/symbol
- **Stock search:** 1 request/query
- **Historical data:** 1 request/symbol

**Best Practices:**
1. Cache dữ liệu company info trong MongoDB sau lần đầu fetch
2. Chỉ bật MarketStack cho cổ phiếu US
3. Sử dụng MongoDB cho cổ phiếu VN
4. Implement rate limiting để tránh vượt quota

### Caching Strategy (Future Enhancement)

```go
// Pseudo-code
func (s *MarketStackStockService) GetCompanyInfo(symbol string) (interface{}, error) {
    // 1. Check cache in MongoDB (updated < 24h)
    cached, err := s.repository.GetCachedCompanyInfo(symbol)
    if err == nil && !cached.IsStale() {
        return cached, nil
    }
    
    // 2. Fetch from MarketStack
    if s.useMarketStack {
        profile, err := s.marketStackClient.GetCompanyProfile(symbol)
        if err == nil {
            // 3. Update cache
            s.repository.UpdateCompanyInfoCache(symbol, profile)
            return profile, nil
        }
    }
    
    // 4. Fallback to old cache or MongoDB
    return s.repository.GetCompanyInfo(symbol)
}
```

## Troubleshooting

### Issue: "Company not found"

**Causes:**
- Symbol không tồn tại trên MarketStack
- Symbol không có trong MongoDB
- API key không đúng

**Solutions:**
1. Kiểm tra symbol có đúng không
2. Kiểm tra MarketStack API key trong .env
3. Kiểm tra logs: `docker logs stock-backend --tail 50`
4. Test trực tiếp MarketStack API

### Issue: Thông tin không đầy đủ

**Cause:** MarketStack free tier không trả về đầy đủ thông tin

**Solution:** 
- Nâng cấp MarketStack plan (Professional: $79/tháng)
- Hoặc nhập dữ liệu thủ công vào MongoDB cho các cổ phiếu quan trọng

### Issue: API rate limit exceeded

**Cause:** Vượt quá 100 requests/tháng

**Solutions:**
1. Kiểm tra usage: https://marketstack.com/dashboard
2. Implement caching
3. Giới hạn số symbol được tra cứu
4. Sử dụng MongoDB cho phần lớn requests

## Future Enhancements

### Phase 2
- [ ] Cache company info trong MongoDB (TTL: 24h)
- [ ] Tích hợp thêm API: Alpha Vantage, IEX Cloud
- [ ] Thêm biểu đồ financial data (revenue, profit trends)
- [ ] Export company report to PDF

### Phase 3
- [ ] Real-time news feed về công ty
- [ ] Social sentiment analysis
- [ ] Peer comparison (so sánh với đối thủ)
- [ ] AI-powered company insights

## API Documentation Reference

- **MarketStack Tickers API:** https://marketstack.com/documentation#tickers
- **MarketStack EOD Data:** https://marketstack.com/documentation#eod
- **Go JSON Unmarshaling:** https://golang.org/pkg/encoding/json/

## Support

Nếu gặp vấn đề:
1. Kiểm tra logs: `docker logs stock-backend`
2. Verify API key: check .env file
3. Test endpoint: `curl http://localhost:8080/api/health`
4. Check browser console: F12 → Console tab

---

**Last Updated:** January 18, 2026
**Version:** 1.0.0
**Author:** Stock Trading Platform Team
