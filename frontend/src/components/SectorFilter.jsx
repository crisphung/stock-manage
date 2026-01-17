import { useState, useEffect } from 'react'
import { stockAPI } from '../services/api'
import './SectorFilter.css'

function SectorFilter({ onStockSelect }) {
  const [sectors, setSectors] = useState([])
  const [selectedSector, setSelectedSector] = useState(null)
  const [stocks, setStocks] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  useEffect(() => {
    loadSectors()
  }, [])

  const loadSectors = async () => {
    try {
      const data = await stockAPI.getSectors()
      setSectors(data.sectors || [])
    } catch (err) {
      setError('Không thể tải danh sách ngành')
      console.error('Sector load error:', err)
    }
  }

  const handleSectorClick = async (sector) => {
    setSelectedSector(sector.code)
    setLoading(true)
    setError(null)

    try {
      const data = await stockAPI.getStocksBySector(sector.code)
      setStocks(data.stocks || [])
    } catch (err) {
      setError('Không thể tải danh sách cổ phiếu')
      console.error('Stocks load error:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleStockClick = async (stock) => {
    try {
      const detailData = await stockAPI.getStockDetail(stock.symbol)
      onStockSelect(detailData)
    } catch (err) {
      setError('Không thể tải thông tin chi tiết')
      console.error('Detail error:', err)
    }
  }

  return (
    <div className="sector-filter">
      <div className="sectors-grid">
        {sectors.map((sector) => (
          <button
            key={sector.code}
            className={`sector-button ${selectedSector === sector.code ? 'active' : ''}`}
            onClick={() => handleSectorClick(sector)}
          >
            {sector.name}
          </button>
        ))}
      </div>

      {loading && <div className="sector-loading">Đang tải...</div>}
      
      {error && <div className="sector-error">{error}</div>}

      {stocks.length > 0 && (
        <div className="stocks-list">
          <h3 className="stocks-list-title">
            Danh sách cổ phiếu ({stocks.length})
          </h3>
          <div className="stocks-grid">
            {stocks.map((stock) => (
              <div
                key={stock.symbol}
                className="stock-card"
                onClick={() => handleStockClick(stock)}
              >
                <div className="stock-card-header">
                  <span className="stock-symbol">{stock.symbol}</span>
                  <span className={`stock-change ${stock.change >= 0 ? 'positive' : 'negative'}`}>
                    {stock.change >= 0 ? '+' : ''}{stock.changePercent.toFixed(2)}%
                  </span>
                </div>
                <div className="stock-name">{stock.name}</div>
                <div className="stock-price">
                  {stock.currentPrice.toLocaleString('vi-VN')} đ
                </div>
                <div className="stock-exchange">{stock.exchange}</div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

export default SectorFilter
