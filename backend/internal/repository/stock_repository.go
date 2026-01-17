package repository

import (
	"errors"
	"stock-backend/internal/models"
	"strings"
	"time"
)

// StockRepository defines the interface for stock data operations
type StockRepository interface {
	SearchStocks(query string) ([]models.Stock, error)
	GetStockBySymbol(symbol string) (*models.Stock, error)
	GetStockHistory(symbol string, from, to time.Time) (*models.StockHistory, error)
	GetSectors() ([]models.Sector, error)
	GetStocksBySector(sector string) ([]models.Stock, error)
	GetCompanyInfo(symbol string) (interface{}, error)
}

// MockStockRepository is a mock implementation for development
type MockStockRepository struct {
	stocks  []models.Stock
	sectors []models.Sector
}

// NewMockStockRepository creates a new mock repository with sample data
func NewMockStockRepository() *MockStockRepository {
	return &MockStockRepository{
		stocks: getMockStocks(),
		sectors: []models.Sector{
			{Code: "banking", Name: "Ngân hàng"},
			{Code: "technology", Name: "Công nghệ"},
			{Code: "real-estate", Name: "Bất động sản"},
			{Code: "energy", Name: "Năng lượng"},
			{Code: "retail", Name: "Bán lẻ"},
			{Code: "manufacturing", Name: "Sản xuất"},
		},
	}
}

func (r *MockStockRepository) SearchStocks(query string) ([]models.Stock, error) {
	query = strings.ToUpper(strings.TrimSpace(query))
	var results []models.Stock

	for _, stock := range r.stocks {
		if strings.Contains(strings.ToUpper(stock.Symbol), query) ||
			strings.Contains(strings.ToUpper(stock.Name), query) {
			results = append(results, stock)
		}
	}

	return results, nil
}

func (r *MockStockRepository) GetStockBySymbol(symbol string) (*models.Stock, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))

	for _, stock := range r.stocks {
		if stock.Symbol == symbol {
			return &stock, nil
		}
	}

	return nil, errors.New("stock not found")
}

func (r *MockStockRepository) GetStockHistory(symbol string, from, to time.Time) (*models.StockHistory, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))

	// Generate mock historical data
	history := &models.StockHistory{
		Symbol: symbol,
		Data:   generateMockHistory(from, to),
	}

	return history, nil
}

func (r *MockStockRepository) GetSectors() ([]models.Sector, error) {
	return r.sectors, nil
}

func (r *MockStockRepository) GetStocksBySector(sector string) ([]models.Stock, error) {
	var results []models.Stock

	for _, stock := range r.stocks {
		if strings.EqualFold(stock.Sector, sector) {
			results = append(results, stock)
		}
	}

	return results, nil
}

func (r *MockStockRepository) GetCompanyInfo(symbol string) (interface{}, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))

	// Return mock company data
	companies := map[string]interface{}{
		"VNM": map[string]interface{}{
			"symbol":          "VNM",
			"companyName":     "Công ty Cổ phần Sữa Việt Nam",
			"companyNameEn":   "Vietnam Dairy Products Joint Stock Company",
			"shortName":       "Vinamilk",
			"taxCode":         "0300588569",
			"establishedDate": "1976-01-20T00:00:00Z",
			"address": map[string]string{
				"street":   "10 Tân Trào, Phường Tân Phú",
				"ward":     "Tân Phú",
				"district": "Quận 7",
				"city":     "TP. Hồ Chí Minh",
				"country":  "Việt Nam",
			},
			"contact": map[string]string{
				"phone":   "+84 28 54 155 555",
				"fax":     "+84 28 54 161 394",
				"email":   "ir@vinamilk.com.vn",
				"website": "https://www.vinamilk.com.vn",
			},
			"industry": map[string]interface{}{
				"primary": "Sản xuất sữa và các sản phẩm từ sữa",
				"icbCode": "3577",
				"icbName": "Food Producers",
			},
			"capital": map[string]interface{}{
				"charteredCapital":  15100000000000.0,
				"totalShares":       1510000000,
				"outstandingShares": 1500000000,
				"parValue":          10000,
			},
			"description": map[string]string{
				"vi": "Vinamilk là công ty sữa hàng đầu Việt Nam, với hơn 45 năm kinh nghiệm trong ngành sản xuất và kinh doanh sữa. Công ty sở hữu mạng lưới trang trại bò sữa công nghệ cao và hệ thống nhà máy hiện đại.",
			},
		},
	}

	if company, ok := companies[symbol]; ok {
		return company, nil
	}

	return nil, errors.New("company not found")
}

// Helper functions

func getMockStocks() []models.Stock {
	now := time.Now()
	return []models.Stock{
		{
			Symbol:        "VNM",
			Name:          "Vinamilk",
			Exchange:      "HOSE",
			Sector:        "manufacturing",
			CurrentPrice:  82.5,
			Change:        1.5,
			ChangePercent: 1.85,
			Volume:        2500000,
			MarketCap:     150000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "FPT",
			Name:          "FPT Corporation",
			Exchange:      "HOSE",
			Sector:        "technology",
			CurrentPrice:  95.2,
			Change:        -0.8,
			ChangePercent: -0.83,
			Volume:        1800000,
			MarketCap:     120000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "VCB",
			Name:          "Vietcombank",
			Exchange:      "HOSE",
			Sector:        "banking",
			CurrentPrice:  98.5,
			Change:        2.3,
			ChangePercent: 2.39,
			Volume:        3200000,
			MarketCap:     250000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "VHM",
			Name:          "Vinhomes",
			Exchange:      "HOSE",
			Sector:        "real-estate",
			CurrentPrice:  45.8,
			Change:        -1.2,
			ChangePercent: -2.55,
			Volume:        4500000,
			MarketCap:     180000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "HPG",
			Name:          "Hoa Phat Group",
			Exchange:      "HOSE",
			Sector:        "manufacturing",
			CurrentPrice:  28.3,
			Change:        0.5,
			ChangePercent: 1.80,
			Volume:        5600000,
			MarketCap:     95000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "MBB",
			Name:          "MB Bank",
			Exchange:      "HOSE",
			Sector:        "banking",
			CurrentPrice:  26.8,
			Change:        0.3,
			ChangePercent: 1.13,
			Volume:        2100000,
			MarketCap:     85000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "VIC",
			Name:          "Vingroup",
			Exchange:      "HOSE",
			Sector:        "real-estate",
			CurrentPrice:  42.5,
			Change:        1.8,
			ChangePercent: 4.42,
			Volume:        3800000,
			MarketCap:     200000000000,
			UpdatedAt:     now,
		},
		{
			Symbol:        "MSN",
			Name:          "Masan Group",
			Exchange:      "HOSE",
			Sector:        "retail",
			CurrentPrice:  68.2,
			Change:        -0.5,
			ChangePercent: -0.73,
			Volume:        1500000,
			MarketCap:     110000000000,
			UpdatedAt:     now,
		},
	}
}

func generateMockHistory(from, to time.Time) []models.StockDataPoint {
	var data []models.StockDataPoint
	basePrice := 80.0

	// Generate daily data
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		// Skip weekends
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}

		// Generate random price movement
		variation := (float64(d.Unix()%100) - 50) / 100.0
		open := basePrice + variation
		high := open + float64(d.Unix()%50)/50.0
		low := open - float64(d.Unix()%40)/50.0
		close := low + (high-low)*float64(d.Unix()%100)/100.0
		volume := int64(1000000 + (d.Unix() % 3000000))

		data = append(data, models.StockDataPoint{
			Date:   d.Format("2006-01-02"),
			Open:   open,
			High:   high,
			Low:    low,
			Close:  close,
			Volume: volume,
		})

		basePrice = close // Use previous close as next base
	}

	return data
}
