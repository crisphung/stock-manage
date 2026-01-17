import { useState, useEffect } from 'react'
import { stockAPI } from '../services/api'
import StockChart from './StockChart'
import CompanyInfo from './CompanyInfo'
import './StockDetail.css'

function StockDetail({ stock }) {
  const [activeTab, setActiveTab] = useState('price')
  const [timeframe, setTimeframe] = useState('1M')
  const [chartData, setChartData] = useState(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  const timeframes = [
    { label: '1W', days: 7 },
    { label: '1M', days: 30 },
    { label: '3M', days: 90 },
    { label: '6M', days: 180 },
    { label: '1Y', days: 365 },
  ]

  useEffect(() => {
    if (stock) {
      loadChartData()
    }
  }, [stock, timeframe])

  const loadChartData = async () => {
    setLoading(true)
    setError(null)

    const selectedTimeframe = timeframes.find(t => t.label === timeframe)
    const to = new Date()
    const from = new Date()
    from.setDate(from.getDate() - selectedTimeframe.days)

    try {
      const data = await stockAPI.getStockHistory(
        stock.symbol,
        from.toISOString().split('T')[0],
        to.toISOString().split('T')[0]
      )
      setChartData(data)
    } catch (err) {
      setError('Không thể tải dữ liệu biểu đồ')
      console.error('Chart load error:', err)
    } finally {
      setLoading(false)
    }
  }

  const formatNumber = (num) => {
    return new Intl.NumberFormat('vi-VN').format(num)
  }

  const formatMarketCap = (value) => {
    if (value >= 1e12) {
      return `${(value / 1e12).toFixed(2)} nghìn tỷ`
    } else if (value >= 1e9) {
      return `${(value / 1e9).toFixed(2)} tỷ`
    }
    return formatNumber(value)
  }

  if (!stock) return null

  return (
    <div className="stock-detail">
      {/* Tabs */}
      <div className="stock-tabs">
        <button
          className={`tab-button ${activeTab === 'price' ? 'active' : ''}`}
          onClick={() => setActiveTab('price')}
        >
          📊 Giá cổ phiếu
        </button>
        <button
          className={`tab-button ${activeTab === 'company' ? 'active' : ''}`}
          onClick={() => setActiveTab('company')}
        >
          🏢 Thông tin công ty
        </button>
      </div>

      <div className="stock-header">
        <div className="stock-title-section">
          <h2 className="stock-title">
            <span className="stock-symbol-large">{stock.symbol}</span>
            <span className="stock-name-large">{stock.name}</span>
          </h2>
          <div className="stock-meta">
            <span className="stock-exchange-badge">{stock.exchange}</span>
            <span className="stock-sector-badge">{getSectorName(stock.sector)}</span>
          </div>
        </div>
        
        <div className="stock-price-section">
          <div className="current-price">
            {formatNumber(stock.currentPrice)} đ
          </div>
          <div className={`price-change ${stock.change >= 0 ? 'positive' : 'negative'}`}>
            {stock.change >= 0 ? '+' : ''}
            {formatNumber(stock.change)} ({stock.change >= 0 ? '+' : ''}
            {stock.changePercent.toFixed(2)}%)
          </div>
        </div>
      </div>

      {/* Tab Content */}
      {activeTab === 'price' && (
        <div className="chart-section">
          <div className="chart-header">
            <h3 className="chart-title">Biểu đồ giá</h3>
            <div className="timeframe-selector">
              {timeframes.map((tf) => (
                <button
                  key={tf.label}
                  className={`timeframe-button ${timeframe === tf.label ? 'active' : ''}`}
                  onClick={() => setTimeframe(tf.label)}
                >
                  {tf.label}
                </button>
              ))}
            </div>
          </div>

          {loading && <div className="chart-loading">Đang tải biểu đồ...</div>}
          {error && <div className="chart-error">{error}</div>}
          {chartData && !loading && (
            <StockChart 
              data={chartData} 
              symbol={stock.symbol}
              onRefresh={loadChartData}
            />
          )}
        </div>
      )}

      {activeTab === 'company' && (
        <CompanyInfo symbol={stock.symbol} />
      )}
    </div>
  )
}

function getSectorName(sectorId) {
  const sectors = {
    'banking': 'Ngân hàng',
    'technology': 'Công nghệ',
    'real-estate': 'Bất động sản',
    'energy': 'Năng lượng',
    'retail': 'Bán lẻ',
    'manufacturing': 'Sản xuất',
  }
  return sectors[sectorId] || sectorId
}

export default StockDetail
