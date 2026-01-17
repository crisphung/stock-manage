package services

import (
	"stock-backend/internal/models"
	"stock-backend/internal/repository"
	"time"
)

// StockService handles business logic for stocks
type StockService struct {
	repo repository.StockRepository
}

// NewStockService creates a new stock service
func NewStockService(repo repository.StockRepository) *StockService {
	return &StockService{
		repo: repo,
	}
}

// SearchStocks searches for stocks by query
func (s *StockService) SearchStocks(query string) ([]models.Stock, error) {
	if query == "" {
		return []models.Stock{}, nil
	}
	return s.repo.SearchStocks(query)
}

// GetStockBySymbol retrieves a stock by its symbol
func (s *StockService) GetStockBySymbol(symbol string) (*models.Stock, error) {
	return s.repo.GetStockBySymbol(symbol)
}

// GetStockHistory retrieves historical data for a stock
func (s *StockService) GetStockHistory(symbol string, from, to time.Time) (*models.StockHistory, error) {
	// Validate date range
	if from.After(to) {
		from, to = to, from
	}

	return s.repo.GetStockHistory(symbol, from, to)
}

// GetSectors retrieves all available sectors
func (s *StockService) GetSectors() ([]models.Sector, error) {
	return s.repo.GetSectors()
}

// GetStocksBySector retrieves all stocks in a sector
func (s *StockService) GetStocksBySector(sector string) ([]models.Stock, error) {
	return s.repo.GetStocksBySector(sector)
}

// GetCompanyInfo retrieves detailed company information
func (s *StockService) GetCompanyInfo(symbol string) (interface{}, error) {
	return s.repo.GetCompanyInfo(symbol)
}
