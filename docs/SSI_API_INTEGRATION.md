# SSI iBoard API Integration

## Overview

Ứng dụng đã được tích hợp với SSI iBoard API để lấy dữ liệu thời gian thực từ thị trường chứng khoán Việt Nam.

## Cấu hình

### Environment Variables

```bash
# Enable SSI API
USE_SSI_API=true

# Disable SSI API (use MongoDB only)
USE_SSI_API=false
```

### Chế độ hoạt động

**1. SSI API Mode (`USE_SSI_API=true`)**
- Primary: Lấy dữ liệu real-time từ SSI iBoard
- Fallback: Nếu SSI API fail, tự động chuyển sang MongoDB
- Use case: Production với dữ liệu thời gian thực

**2. MongoDB Only Mode (`USE_SSI_API=false`)**
- Chỉ sử dụng dữ liệu từ MongoDB
- Không gọi external API
- Use case: Development, testing, hoặc khi không cần real-time data

**3. Mock Mode (`USE_MONGODB=false, USE_SSI_API=false`)**
- Sử dụng mock data
- Use case: Development không cần database

## SSI iBoard API Endpoints

### Available Endpoints

**1. Get Stock List**
```
GET https://iboard-api.ssi.com.vn/statistics/charts/getStockList
Query params: exchange (HOSE, HNX, UPCOM)
```

**2. Get Stock Info**
```
GET https://iboard-api.ssi.com.vn/statistics/charts/getStockInfo
Query params: stockCode
```

**3. Get Stock History**
```
GET https://iboard-api.ssi.com.vn/statistics/charts/history
Query params: symbol, fromDate, toDate, pageIndex, pageSize
```

## Implementation Details

### Architecture

```
Frontend → Backend API → SSI Service Layer → SSI Client
                              ↓ (fallback)
                         MongoDB Repository
```

### Files Created

1. **`backend/internal/external/ssi_client.go`**
   - HTTP client for SSI API
   - Data models for SSI responses
   - Methods: GetStockList, GetStockInfo, GetStockHistory

2. **`backend/internal/services/ssi_stock_service.go`**
   - Service layer with fallback logic
   - Converts SSI data to internal models
   - Implements StockService interface

3. **Updated `backend/cmd/server/main.go`**
   - Initialize SSI service based on env vars
   - Health check shows data source

## Usage

### Enable SSI API

**Docker Compose:**
```bash
# Edit docker-compose.yml
environment:
  - USE_SSI_API=true

# Restart
docker-compose up -d --build backend
```

**Local Development:**
```bash
# Edit backend/.env
USE_SSI_API=true

# Run
cd backend
go run cmd/server/main.go
```

### Test SSI Integration

```bash
# Check health endpoint
curl http://localhost:8080/api/health
# Response: {"status":"ok","dataSource":"ssi-api+mongodb"}

# Search stocks (will use SSI if available)
curl "http://localhost:8080/api/stocks/search?q=VNM"

# Get stock detail
curl http://localhost:8080/api/stocks/VNM

# Get stock history
curl "http://localhost:8080/api/stocks/VNM/history?from=2026-01-01&to=2026-01-18"
```

## Error Handling

### Automatic Fallback

Khi SSI API gặp lỗi, hệ thống tự động:
1. Log error message
2. Fallback sang MongoDB
3. Trả về dữ liệu từ cache
4. User không thấy lỗi

### Common Issues

**1. SSI API Rate Limit**
- SSI có rate limit (chưa công bố chính thức)
- Solution: Implement caching layer với MongoDB

**2. SSI API Timeout**
- Default timeout: 10 seconds
- Automatically falls back to MongoDB

**3. Network Issues**
- Backend needs internet access
- Check firewall/proxy settings

## Caching Strategy (Future Enhancement)

```go
// Recommended caching approach
1. Check MongoDB cache (< 1 minute old) → Return cached data
2. If cache expired → Fetch from SSI API
3. Update MongoDB cache
4. Return fresh data
5. If SSI fails → Return stale cache + log warning
```

## Performance Considerations

**Without Caching:**
- Each request → SSI API call
- Slower response time
- Risk of rate limiting

**With MongoDB Cache:**
- Fast response from cache
- Reduced SSI API calls
- Better reliability

## Rate Limiting (Best Practices)

```go
// Implement rate limiter
import "golang.org/x/time/rate"

type RateLimitedSSIClient struct {
    *SSIClient
    limiter *rate.Limiter
}

// Allow 10 requests per second
limiter := rate.NewLimiter(10, 1)
```

## Monitoring

### Metrics to Track

1. **SSI API Success Rate**
   - % of successful SSI API calls
   - Track fallback frequency

2. **Response Time**
   - SSI API response time
   - MongoDB fallback response time

3. **Cache Hit Rate**
   - % of requests served from cache
   - Cache effectiveness

### Logging

```bash
# View logs
docker logs stock-backend -f

# Look for:
[INFO] Using SSI iBoard API with MongoDB fallback
[ERROR] SSI API error, falling back to repository: ...
```

## API Limitations

### SSI iBoard (Free)

- ✅ No API key required
- ✅ Real-time data
- ✅ Historical data
- ❌ No official rate limit documentation
- ❌ No SLA guarantee
- ❌ May change without notice

### Recommendations

1. **Always enable MongoDB fallback**
2. **Implement caching** to reduce API calls
3. **Monitor API availability**
4. **Have backup data source** ready

## Future Enhancements

1. **Caching Layer**
   - Redis for fast cache
   - MongoDB as persistent cache
   - TTL-based invalidation

2. **Multiple Data Sources**
   - VNDirect API as backup
   - Finnhub for international stocks
   - Alpha Vantage for fundamentals

3. **WebSocket Support**
   - Real-time price updates
   - Live trading data
   - Push notifications

4. **Rate Limiting**
   - Token bucket algorithm
   - Per-user rate limits
   - API key management

## Testing

```bash
# Test SSI client
cd backend
go test ./internal/external -v

# Test with SSI enabled
USE_SSI_API=true go run cmd/server/main.go

# Test fallback (disconnect internet)
# Should still work with MongoDB data
```

## Production Checklist

- [ ] Enable USE_SSI_API=true
- [ ] Configure MongoDB as cache
- [ ] Set up monitoring/alerts
- [ ] Test fallback mechanism
- [ ] Document rate limits encountered
- [ ] Set up error tracking (Sentry)
- [ ] Configure logging aggregation
- [ ] Load test with expected traffic

---

**Note:** SSI iBoard API là unofficial API. Không có documentation chính thức. Use at your own risk in production.
