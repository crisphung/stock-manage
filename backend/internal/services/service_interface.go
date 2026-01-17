package services

import (
	"stock-backend/internal/models"
	"time"
)

// StockServiceInterface defines methods for stock operations
type StockServiceInterface interface {
	SearchStocks(query string) ([]models.Stock, error)
	GetStockBySymbol(symbol string) (*models.Stock, error)
	GetStockHistory(symbol string, from, to time.Time) (*models.StockHistory, error)
	GetSectors() ([]models.Sector, error)
	GetStocksBySector(sector string) ([]models.Stock, error)
	GetCompanyInfo(symbol string) (interface{}, error)
}
