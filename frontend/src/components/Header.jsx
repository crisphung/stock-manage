import './Header.css'

function Header() {
  return (
    <header className="header">
      <div className="header-container">
        <div className="header-content">
          <h1 className="header-title">
            <span className="header-icon">📈</span>
            Stock Info
          </h1>
          <p className="header-subtitle">Tra cứu thông tin chứng khoán Việt Nam</p>
        </div>
      </div>
    </header>
  )
}

export default Header
