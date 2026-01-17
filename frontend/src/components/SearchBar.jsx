import { useState, useEffect } from 'react'
import { stockAPI } from '../services/api'
import './SearchBar.css'

function SearchBar({ onStockSelect }) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [showResults, setShowResults] = useState(false)

  useEffect(() => {
    if (query.length < 1) {
      setResults([])
      setShowResults(false)
      return
    }

    const delayDebounceFn = setTimeout(() => {
      searchStocks()
    }, 300)

    return () => clearTimeout(delayDebounceFn)
  }, [query])

  const searchStocks = async () => {
    setLoading(true)
    setError(null)

    try {
      const data = await stockAPI.searchStocks(query)
      setResults(data.stocks || [])
      setShowResults(true)
    } catch (err) {
      setError('Không thể tìm kiếm. Vui lòng thử lại.')
      console.error('Search error:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleSelectStock = async (stock) => {
    setQuery(stock.symbol)
    setShowResults(false)
    
    try {
      const detailData = await stockAPI.getStockDetail(stock.symbol)
      onStockSelect(detailData)
    } catch (err) {
      setError('Không thể tải thông tin chi tiết')
      console.error('Detail error:', err)
    }
  }

  return (
    <div className="search-bar">
      <div className="search-input-wrapper">
        <input
          type="text"
          className="search-input"
          placeholder="Nhập mã chứng khoán (VD: VNM, FPT, VCB...)"
          value={query}
          onChange={(e) => setQuery(e.target.value.toUpperCase())}
          onFocus={() => results.length > 0 && setShowResults(true)}
        />
        <span className="search-icon">🔍</span>
      </div>

      {loading && <div className="search-loading">Đang tìm kiếm...</div>}
      
      {error && <div className="search-error">{error}</div>}

      {showResults && results.length > 0 && (
        <div className="search-results">
          {results.map((stock) => (
            <div
              key={stock.symbol}
              className="search-result-item"
              onClick={() => handleSelectStock(stock)}
            >
              <div className="result-main">
                <span className="result-symbol">{stock.symbol}</span>
                <span className="result-name">{stock.name}</span>
              </div>
              <div className="result-meta">
                <span className="result-exchange">{stock.exchange}</span>
                <span className={`result-change ${stock.change >= 0 ? 'positive' : 'negative'}`}>
                  {stock.change >= 0 ? '+' : ''}{stock.changePercent.toFixed(2)}%
                </span>
              </div>
            </div>
          ))}
        </div>
      )}

      {showResults && query && results.length === 0 && !loading && (
        <div className="search-no-results">
          Không tìm thấy kết quả cho "{query}"
        </div>
      )}
    </div>
  )
}

export default SearchBar
