package handlers

import (
	"net/http"
	"stock-backend/internal/services"
	"time"

	"github.com/gin-gonic/gin"
)

// StockHandler handles HTTP requests for stock operations
type StockHandler struct {
	service services.StockServiceInterface
}

// NewStockHandler creates a new stock handler
func NewStockHandler(service services.StockServiceInterface) *StockHandler {
	return &StockHandler{
		service: service,
	}
}

// SearchStocks handles stock search requests
func (h *StockHandler) SearchStocks(c *gin.Context) {
	query := c.Query("q")

	stocks, err := h.service.SearchStocks(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stocks": stocks,
		"total":  len(stocks),
	})
}

// GetStockDetail handles requests for detailed stock information
func (h *StockHandler) GetStockDetail(c *gin.Context) {
	symbol := c.Param("symbol")

	stock, err := h.service.GetStockBySymbol(symbol)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock not found"})
		return
	}

	c.JSON(http.StatusOK, stock)
}

// GetStockHistory handles requests for historical stock data
func (h *StockHandler) GetStockHistory(c *gin.Context) {
	symbol := c.Param("symbol")
	fromStr := c.Query("from")
	toStr := c.Query("to")

	// Default to last 30 days if not specified
	to := time.Now()
	from := to.AddDate(0, 0, -30)

	if fromStr != "" {
		if parsedFrom, err := time.Parse("2006-01-02", fromStr); err == nil {
			from = parsedFrom
		}
	}

	if toStr != "" {
		if parsedTo, err := time.Parse("2006-01-02", toStr); err == nil {
			to = parsedTo
		}
	}

	history, err := h.service.GetStockHistory(symbol, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, history)
}

// GetSectors handles requests for all sectors
func (h *StockHandler) GetSectors(c *gin.Context) {
	sectors, err := h.service.GetSectors()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sectors": sectors,
		"total":   len(sectors),
	})
}

// GetStocksBySector handles requests for stocks in a specific sector
func (h *StockHandler) GetStocksBySector(c *gin.Context) {
	sector := c.Param("sector")

	stocks, err := h.service.GetStocksBySector(sector)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sector": sector,
		"stocks": stocks,
		"total":  len(stocks),
	})
}

// GetCompanyInfo handles requests for detailed company information
func (h *StockHandler) GetCompanyInfo(c *gin.Context) {
	symbol := c.Param("symbol")

	company, err := h.service.GetCompanyInfo(symbol)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		return
	}

	c.JSON(http.StatusOK, company)
}
