package services

import (
	"log"
	"stock-backend/internal/external"
	"stock-backend/internal/models"
	"stock-backend/internal/repository"
	"strings"
	"time"
)

// MarketStackStockService uses MarketStack API with MongoDB fallback
type MarketStackStockService struct {
	marketStackClient *external.MarketStackClient
	repository        repository.StockRepository
	useMarketStack    bool
}

// NewMarketStackStockService creates a service that uses MarketStack API
func NewMarketStackStockService(repo repository.StockRepository, apiKey string, useMarketStack bool) *MarketStackStockService {
	return &MarketStackStockService{
		marketStackClient: external.NewMarketStackClient(apiKey),
		repository:        repo,
		useMarketStack:    useMarketStack,
	}
}

// SearchStocks searches stocks using MarketStack API or fallback to repository
func (s *MarketStackStockService) SearchStocks(query string) ([]models.Stock, error) {
	if s.useMarketStack && query != "" {
		// Try MarketStack API first
		stocks, err := s.searchFromMarketStack(query)
		if err == nil && len(stocks) > 0 {
			return stocks, nil
		}
		log.Printf("MarketStack API error, falling back to repository: %v", err)
	}

	// Fallback to repository
	return s.repository.SearchStocks(query)
}

// GetStockBySymbol gets stock detail from MarketStack or repository
func (s *MarketStackStockService) GetStockBySymbol(symbol string) (*models.Stock, error) {
	if s.useMarketStack {
		stock, err := s.getStockFromMarketStack(symbol)
		if err == nil {
			return stock, nil
		}
		log.Printf("MarketStack API error for %s, falling back to repository: %v", symbol, err)
	}

	return s.repository.GetStockBySymbol(symbol)
}

// GetStockHistory gets historical data from MarketStack or repository
func (s *MarketStackStockService) GetStockHistory(symbol string, from, to time.Time) (*models.StockHistory, error) {
	if s.useMarketStack {
		history, err := s.getHistoryFromMarketStack(symbol, from, to)
		if err == nil {
			return history, nil
		}
		log.Printf("MarketStack API error for history %s, falling back to repository: %v", symbol, err)
	}

	return s.repository.GetStockHistory(symbol, from, to)
}

// GetSectors returns sectors from repository
func (s *MarketStackStockService) GetSectors() ([]models.Sector, error) {
	return s.repository.GetSectors()
}

// GetStocksBySector returns stocks by sector from repository
func (s *MarketStackStockService) GetStocksBySector(sector string) ([]models.Stock, error) {
	return s.repository.GetStocksBySector(sector)
}

// GetCompanyInfo returns company info from MarketStack or repository
func (s *MarketStackStockService) GetCompanyInfo(symbol string) (interface{}, error) {
	if s.useMarketStack {
		profile, err := s.marketStackClient.GetCompanyProfile(symbol)
		if err == nil && profile != nil {
			// Convert MarketStack profile to our format
			return map[string]interface{}{
				"symbol":      profile.Symbol,
				"companyName": profile.Name,
				"exchange":    profile.Exchange.Name,
				"country":     profile.Country,
				"currency":    profile.Currency,
				"marketCap":   profile.MarketCap,
				"sector":      profile.Sector,
				"industry":    profile.Industry,
				"website":     profile.Website,
				"description": profile.Description,
				"ceo":         profile.CEO,
				"employees":   profile.Employees,
				"founded":     profile.Founded,
				"exchangeInfo": map[string]interface{}{
					"name":    profile.Exchange.Name,
					"acronym": profile.Exchange.Acronym,
					"mic":     profile.Exchange.MIC,
					"country": profile.Exchange.Country,
					"city":    profile.Exchange.City,
					"website": profile.Exchange.Website,
				},
				"contact": map[string]interface{}{
					"address": profile.Address,
					"city":    profile.City,
					"state":   profile.State,
					"zip":     profile.Zip,
					"phone":   profile.Phone,
					"website": profile.Website,
				},
			}, nil
		}
		log.Printf("MarketStack API error for company %s, falling back to repository: %v", symbol, err)
	}

	return s.repository.GetCompanyInfo(symbol)
}

// Helper methods to convert MarketStack data to internal models

func (s *MarketStackStockService) searchFromMarketStack(query string) ([]models.Stock, error) {
	// Search by symbol
	queryUpper := strings.ToUpper(query)
	msStock, err := s.marketStackClient.GetStockInfo(queryUpper)
	if err != nil {
		return nil, err
	}

	stock := s.convertMarketStackToStock(*msStock)
	return []models.Stock{stock}, nil
}

func (s *MarketStackStockService) getStockFromMarketStack(symbol string) (*models.Stock, error) {
	msStock, err := s.marketStackClient.GetStockInfo(symbol)
	if err != nil {
		return nil, err
	}

	stock := s.convertMarketStackToStock(*msStock)
	return &stock, nil
}

func (s *MarketStackStockService) getHistoryFromMarketStack(symbol string, from, to time.Time) (*models.StockHistory, error) {
	msHistory, err := s.marketStackClient.GetStockHistory(symbol, from, to)
	if err != nil {
		return nil, err
	}

	var dataPoints []models.StockDataPoint
	for _, point := range msHistory {
		dataPoints = append(dataPoints, models.StockDataPoint{
			Date:   point.Date,
			Open:   point.Open,
			High:   point.High,
			Low:    point.Low,
			Close:  point.Close,
			Volume: int64(point.Volume),
		})
	}

	return &models.StockHistory{
		Symbol: symbol,
		Data:   dataPoints,
	}, nil
}

func (s *MarketStackStockService) convertMarketStackToStock(msStock external.MarketStackStock) models.Stock {
	change := msStock.Close - msStock.Open
	changePercent := 0.0
	if msStock.Open > 0 {
		changePercent = (change / msStock.Open) * 100
	}

	return models.Stock{
		Symbol:        msStock.Symbol,
		Name:          msStock.Name,
		Exchange:      msStock.Exchange,
		CurrentPrice:  msStock.Close,
		OpenPrice:     msStock.Open,
		HighPrice:     msStock.High,
		LowPrice:      msStock.Low,
		ClosePrice:    msStock.Close,
		Change:        change,
		ChangePercent: changePercent,
		Volume:        int64(msStock.Volume),
		Status:        "active",
		UpdatedAt:     time.Now(),
	}
}
