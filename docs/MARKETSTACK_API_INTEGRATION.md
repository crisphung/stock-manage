# MarketStack API Integration

## Overview

Ứng dụng đã được tích hợp với MarketStack API để lấy dữ liệu real-time từ thị trường chứng khoán Mỹ (US stocks).

## Đăng ký API Key

1. Truy cập [MarketStack](https://marketstack.com/signup/free)
2. Đăng ký tài khoản miễn phí
3. Copy API key từ dashboard
4. Free tier: **100 requests/month**

## Cấu hình

### Environment Variables

```bash
# Enable MarketStack API
USE_MARKETSTACK_API=true
MARKETSTACK_API_KEY=your_api_key_here
```

### Chế độ hoạt động

**1. MarketStack API Mode (`USE_MARKETSTACK_API=true`)**
- Primary: Lấy dữ liệu real-time từ MarketStack
- Fallback: Nếu MarketStack API fail, tự động chuyển sang MongoDB
- Use case: Production với dữ liệu US stocks real-time

**2. MongoDB Only Mode (`USE_MARKETSTACK_API=false`)**
- Chỉ sử dụng dữ liệu từ MongoDB
- Không gọi external API
- Use case: Development, testing, hoặc Vietnamese stocks

**3. Mock Mode (`USE_MONGODB=false, USE_MARKETSTACK_API=false`)**
- Sử dụng mock data
- Use case: Development không cần database

## MarketStack API Endpoints

### Available Endpoints

**1. Latest EOD (End of Day)**
```
GET http://api.marketstack.com/v1/eod/latest
Query params: access_key, symbols
```

**2. Historical EOD**
```
GET http://api.marketstack.com/v1/eod
Query params: access_key, symbols, date_from, date_to, limit
```

**3. Tickers**
```
GET http://api.marketstack.com/v1/tickers
Query params: access_key
```

## Implementation Details

### Architecture

```
Frontend → Backend API → MarketStack Service Layer → MarketStack Client
                              ↓ (fallback)
                         MongoDB Repository
```

### Files Created

1. **`backend/internal/external/marketstack_client.go`**
   - HTTP client for MarketStack API
   - Data models for MarketStack responses
   - Methods: GetEODData, GetStockInfo, GetStockHistory

2. **`backend/internal/services/marketstack_stock_service.go`**
   - Service layer with fallback logic
   - Converts MarketStack data to internal models
   - Implements StockServiceInterface

3. **Updated `backend/cmd/server/main.go`**
   - Initialize MarketStack service based on env vars
   - Health check shows data source

## Usage

### Setup

**1. Add API key to `.env`:**
```bash
# In project root
echo "MARKETSTACK_API_KEY=your_api_key_here" > .env
```

**2. Enable in Docker Compose:**
```yaml
# docker-compose.yml
environment:
  - USE_MARKETSTACK_API=true
  - MARKETSTACK_API_KEY=${MARKETSTACK_API_KEY}
```

**3. Restart backend:**
```bash
docker-compose stop backend
docker-compose rm -f backend
docker-compose up -d backend
```

### Test MarketStack Integration

```bash
# Check health endpoint
curl http://localhost:8080/api/health
# Response: {"status":"ok","dataSource":"marketstack-api+mongodb"}

# Search US stocks
curl "http://localhost:8080/api/stocks/search?q=AAPL"

# Get stock detail (Apple)
curl http://localhost:8080/api/stocks/AAPL

# Get stock history
curl "http://localhost:8080/api/stocks/AAPL/history?from=2026-01-01&to=2026-01-17"
```

## Error Handling

### Automatic Fallback

Khi MarketStack API gặp lỗi, hệ thống tự động:
1. Log error message
2. Fallback sang MongoDB
3. Trả về dữ liệu từ cache
4. User không thấy lỗi

### Common Issues

**1. Invalid API Key**
```
Error: {"code":"invalid_access_key","message":"You have not supplied a valid API Access Key"}
Solution: Check MARKETSTACK_API_KEY in .env file
```

**2. Rate Limit Exceeded**
```
Error: {"code":"usage_limit_reached","message":"You have reached your monthly API request quota"}
Solution: Wait until next month or upgrade plan
```

**3. Symbol Not Found**
```
Error: no data found for symbol: XYZ
Solution: Check if symbol is valid US stock (NYSE, NASDAQ, AMEX)
```

## Supported Markets

### ✅ Supported (Free Tier)

- **US Stocks**
  - NYSE (New York Stock Exchange)
  - NASDAQ
  - AMEX (American Stock Exchange)

Examples: AAPL, GOOGL, MSFT, TSLA, AMZN

### ❌ Not Supported (Free Tier)

- Vietnamese stocks (VNM, FPT, VCB, etc.)
- International stocks (除 US)
- Cryptocurrencies
- Forex

**For Vietnamese stocks:** Use MongoDB with seeded data

## API Limits

### Free Tier

- ✅ 100 API requests/month
- ✅ HTTPS encryption
- ✅ Real-time data (15-30 min delay)
- ✅ Historical data (10+ years)
- ❌ No commercial use
- ❌ No redistribution

### Best Practices

**1. Minimize API Calls**
```go
// Bad: Call API every request
for symbol in symbols {
    api.GetStockInfo(symbol)  // 10 calls
}

// Good: Batch request
api.GetEODData(symbols, 10)  // 1 call
```

**2. Use MongoDB Cache**
```go
// Check MongoDB first
stock, err := s.repository.GetStockBySymbol(symbol)
if err == nil && isFresh(stock.UpdatedAt) {
    return stock  // Use cache
}
// Only call API if cache is stale
```

**3. Handle Errors Gracefully**
```go
if err := s.marketStackClient.GetStockInfo(symbol); err != nil {
    log.Printf("MarketStack error: %v", err)
    return s.repository.GetStockBySymbol(symbol)  // Fallback
}
```

## Performance Considerations

**Without Caching:**
- Each request → MarketStack API call
- Slower response time
- Risk of rate limiting

**With MongoDB Cache:**
- Fast response from cache
- Reduced MarketStack API calls
- Better reliability
- Stay within 100 requests/month limit

## Rate Limiting Strategy

```go
// Recommended: Track API usage
type APIUsageTracker struct {
    callsThisMonth int
    lastReset      time.Time
}

func (t *APIUsageTracker) CanCallAPI() bool {
    if time.Since(t.lastReset) > 30*24*time.Hour {
        t.callsThisMonth = 0
        t.lastReset = time.Now()
    }
    return t.callsThisMonth < 100
}
```

## Monitoring

### Metrics to Track

1. **MarketStack API Success Rate**
   - % of successful MarketStack API calls
   - Track fallback frequency

2. **Response Time**
   - MarketStack API response time
   - MongoDB fallback response time

3. **API Usage**
   - Calls per day/month
   - Track against 100/month limit

### Logging

```bash
# View logs
docker logs stock-backend -f

# Look for:
[INFO] Using MarketStack API with MongoDB fallback
[ERROR] MarketStack API error, falling back to repository: ...
```

## Example API Responses

### Get Stock Info (AAPL)

```json
{
  "symbol": "AAPL",
  "name": "Apple Inc",
  "exchange": "XNAS",
  "open": 257.9,
  "high": 258.9,
  "low": 254.93,
  "close": 255.53,
  "volume": 72018600,
  "date": "2026-01-17",
  "change": -2.37,
  "change_percent": -0.92
}
```

### Get Stock History

```json
{
  "symbol": "AAPL",
  "data": [
    {
      "date": "2026-01-17",
      "open": 257.9,
      "high": 258.9,
      "low": 254.93,
      "close": 255.53,
      "volume": 72018600
    },
    {
      "date": "2026-01-16",
      "open": 260.5,
      "high": 262.3,
      "low": 258.1,
      "close": 259.8,
      "volume": 68542100
    }
  ]
}
```

## Troubleshooting

### Problem: API calls not working

**Check 1: API key loaded?**
```bash
docker exec stock-backend env | grep MARKETSTACK
# Should show: MARKETSTACK_API_KEY=your_key
```

**Check 2: Container restarted?**
```bash
docker-compose stop backend
docker-compose rm -f backend
docker-compose up -d backend
```

**Check 3: Logs**
```bash
docker logs stock-backend --tail 20
```

### Problem: 401 Unauthorized

**Solution:** API key invalid or missing
```bash
# Check .env file
cat .env
# Should contain: MARKETSTACK_API_KEY=your_actual_key

# Restart backend
docker-compose up -d backend
```

### Problem: 429 Rate Limit

**Solution:** Exceeded 100 requests/month
- Wait until next month
- Use MongoDB fallback
- Upgrade MarketStack plan

## Production Checklist

- [ ] Add valid MARKETSTACK_API_KEY to .env
- [ ] Set USE_MARKETSTACK_API=true
- [ ] Configure MongoDB as cache
- [ ] Test fallback mechanism
- [ ] Monitor API usage (stay under 100/month)
- [ ] Set up error tracking (Sentry)
- [ ] Configure logging aggregation
- [ ] Document supported symbols

## Alternative APIs

If MarketStack không đáp ứng nhu cầu:

**1. Alpha Vantage** (Free: 5 calls/min)
- More stock data
- Technical indicators
- Forex & crypto

**2. Finnhub** (Free: 60 calls/min)
- Real-time data
- News & sentiment
- WebSocket support

**3. VNDirect** (Vietnamese stocks)
- VN-INDEX data
- Vietnamese market only
- Requires registration

---

**Note:** MarketStack free tier chỉ support US stocks. Để tra cứu cổ phiếu Việt Nam, sử dụng MongoDB với dữ liệu seed hoặc tích hợp VNDirect API.
