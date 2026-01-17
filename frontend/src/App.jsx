import { useState } from 'react'
import Header from './components/Header'
import SearchBar from './components/SearchBar'
import StockDetail from './components/StockDetail'
import SectorFilter from './components/SectorFilter'
import './App.css'

function App() {
  const [selectedStock, setSelectedStock] = useState(null)
  const [searchMode, setSearchMode] = useState('symbol') // 'symbol' or 'sector'

  const handleStockSelect = (stock) => {
    setSelectedStock(stock)
  }

  const handleModeChange = (mode) => {
    setSearchMode(mode)
    setSelectedStock(null)
  }

  return (
    <div className="app">
      <Header />
      
      <div className="container">
        <div className="search-section">
          <div className="mode-toggle">
            <button 
              className={searchMode === 'symbol' ? 'active' : ''}
              onClick={() => handleModeChange('symbol')}
            >
              Tìm theo mã CK
            </button>
            <button 
              className={searchMode === 'sector' ? 'active' : ''}
              onClick={() => handleModeChange('sector')}
            >
              Tìm theo ngành
            </button>
          </div>

          {searchMode === 'symbol' ? (
            <SearchBar onStockSelect={handleStockSelect} />
          ) : (
            <SectorFilter onStockSelect={handleStockSelect} />
          )}
        </div>

        {selectedStock && (
          <StockDetail stock={selectedStock} />
        )}

        {!selectedStock && (
          <div className="welcome-message">
            <h2>Chào mừng đến với hệ thống tra cứu chứng khoán</h2>
            <p>Vui lòng tìm kiếm mã chứng khoán hoặc chọn ngành để xem thông tin chi tiết</p>
          </div>
        )}
      </div>
    </div>
  )
}

export default App
