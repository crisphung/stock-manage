# Backend README

## Cấu trúc dự án

```
backend/
├── cmd/
│   └── server/
│       └── main.go           # Entry point
├── internal/
│   ├── handlers/
│   │   └── stock_handler.go  # HTTP handlers
│   ├── models/
│   │   └── stock.go          # Data models
│   ├── services/
│   │   └── stock_service.go  # Business logic
│   └── repository/
│       └── stock_repository.go # Data access layer
├── go.mod
├── go.sum
├── .env.example
└── Dockerfile
```

## Chạy server

```bash
# Development
go run cmd/server/main.go

# Build
go build -o main cmd/server/main.go
./main
```

## API Documentation

### Search Stocks
```
GET /api/stocks/search?q=VNM
Response: {
  "stocks": [...],
  "total": 1
}
```

### Get Stock Detail
```
GET /api/stocks/VNM
Response: {
  "symbol": "VNM",
  "name": "Vinamilk",
  ...
}
```

### Get Stock History
```
GET /api/stocks/VNM/history?from=2024-01-01&to=2024-01-31
Response: {
  "symbol": "VNM",
  "data": [...]
}
```

## Thêm nguồn dữ liệu thực

Hiện tại backend sử dụng mock data. Để tích hợp API thực:

1. Tạo file mới trong `internal/repository/`:
```go
// external_api_repository.go
type ExternalAPIRepository struct {
    apiKey string
    client *http.Client
}

func (r *ExternalAPIRepository) GetStockBySymbol(symbol string) (*models.Stock, error) {
    // Implement API call
}
```

2. Update `cmd/server/main.go` để sử dụng repository mới:
```go
stockRepo := repository.NewExternalAPIRepository(apiKey)
```

## Dependencies

- `gin-gonic/gin` - Web framework
- `gin-contrib/cors` - CORS middleware
- `joho/godotenv` - Environment variables
