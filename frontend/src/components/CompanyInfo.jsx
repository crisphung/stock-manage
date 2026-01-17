import { useState, useEffect } from 'react'
import { stockAPI } from '../services/api'
import './CompanyInfo.css'

function CompanyInfo({ symbol }) {
  const [company, setCompany] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    loadCompanyInfo()
  }, [symbol])

  const loadCompanyInfo = async () => {
    setLoading(true)
    setError(null)

    try {
      const data = await stockAPI.getCompanyInfo(symbol)
      setCompany(data)
    } catch (err) {
      setError('Không thể tải thông tin công ty')
      console.error('Company info error:', err)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return <div className="company-loading">Đang tải thông tin công ty...</div>
  }

  if (error) {
    return <div className="company-error">{error}</div>
  }

  if (!company) {
    return <div className="company-no-data">Không có thông tin công ty</div>
  }

  const formatNumber = (num) => {
    return new Intl.NumberFormat('vi-VN').format(num)
  }

  const formatCurrency = (value) => {
    if (value >= 1e12) {
      return `${(value / 1e12).toFixed(2)} nghìn tỷ VND`
    } else if (value >= 1e9) {
      return `${(value / 1e9).toFixed(2)} tỷ VND`
    }
    return formatNumber(value) + ' VND'
  }

  return (
    <div className="company-info">
      {/* Company Header */}
      <div className="company-header">
        {company.media?.logo && (
          <img src={company.media.logo} alt={company.companyName} className="company-logo" />
        )}
        <div className="company-title-section">
          <h2 className="company-name">{company.companyName}</h2>
          {company.companyNameEn && (
            <p className="company-name-en">{company.companyNameEn}</p>
          )}
          <p className="company-short-name">{company.shortName}</p>
        </div>
      </div>

      {/* Description */}
      {company.description?.vi && (
        <div className="company-section">
          <h3 className="section-title">Giới thiệu</h3>
          <p className="company-description">{company.description.vi}</p>
        </div>
      )}

      {/* Basic Info */}
      <div className="company-section">
        <h3 className="section-title">Thông tin cơ bản</h3>
        <div className="info-grid">
          <div className="info-item">
            <span className="info-label">Mã số thuế</span>
            <span className="info-value">{company.taxCode}</span>
          </div>
          <div className="info-item">
            <span className="info-label">Ngày thành lập</span>
            <span className="info-value">
              {new Date(company.establishedDate).toLocaleDateString('vi-VN')}
            </span>
          </div>
          <div className="info-item">
            <span className="info-label">Ngành chính</span>
            <span className="info-value">{company.industry?.primary}</span>
          </div>
          <div className="info-item">
            <span className="info-label">Mã ICB</span>
            <span className="info-value">{company.industry?.icbCode} - {company.industry?.icbName}</span>
          </div>
        </div>
      </div>

      {/* Contact Information */}
      <div className="company-section">
        <h3 className="section-title">Thông tin liên hệ</h3>
        <div className="contact-info">
          <div className="contact-item">
            <span className="contact-icon">📍</span>
            <div className="contact-details">
              <strong>Địa chỉ:</strong>
              <p>
                {company.address?.street}, {company.address?.ward}, {company.address?.district}, {company.address?.city}
              </p>
            </div>
          </div>
          <div className="contact-item">
            <span className="contact-icon">📞</span>
            <div className="contact-details">
              <strong>Điện thoại:</strong> {company.contact?.phone}
            </div>
          </div>
          <div className="contact-item">
            <span className="contact-icon">📠</span>
            <div className="contact-details">
              <strong>Fax:</strong> {company.contact?.fax}
            </div>
          </div>
          <div className="contact-item">
            <span className="contact-icon">📧</span>
            <div className="contact-details">
              <strong>Email:</strong> {company.contact?.email}
            </div>
          </div>
          <div className="contact-item">
            <span className="contact-icon">🌐</span>
            <div className="contact-details">
              <strong>Website:</strong>{' '}
              <a href={company.contact?.website} target="_blank" rel="noopener noreferrer">
                {company.contact?.website}
              </a>
            </div>
          </div>
        </div>
      </div>

      {/* Capital Information */}
      <div className="company-section">
        <h3 className="section-title">Thông tin vốn</h3>
        <div className="capital-grid">
          <div className="capital-item">
            <div className="capital-label">Vốn điều lệ</div>
            <div className="capital-value">{formatCurrency(company.capital?.charteredCapital)}</div>
          </div>
          <div className="capital-item">
            <div className="capital-label">Tổng số cổ phiếu</div>
            <div className="capital-value">{formatNumber(company.capital?.totalShares)}</div>
          </div>
          <div className="capital-item">
            <div className="capital-label">CP lưu hành</div>
            <div className="capital-value">{formatNumber(company.capital?.outstandingShares)}</div>
          </div>
          <div className="capital-item">
            <div className="capital-label">Mệnh giá</div>
            <div className="capital-value">{formatNumber(company.capital?.parValue)} VND</div>
          </div>
        </div>
      </div>

      {/* Management */}
      {company.management && company.management.length > 0 && (
        <div className="company-section">
          <h3 className="section-title">Ban lãnh đạo</h3>
          <div className="management-list">
            {company.management.map((person, index) => (
              <div key={index} className="management-item">
                <div className="management-info">
                  <strong>{person.name}</strong>
                  <span className="management-position">{person.position}</span>
                </div>
                <div className="management-shares">
                  {formatNumber(person.shares)} CP ({person.ownership}%)
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Major Shareholders */}
      {company.majorShareholders && company.majorShareholders.length > 0 && (
        <div className="company-section">
          <h3 className="section-title">Cổ đông lớn</h3>
          <div className="shareholders-list">
            {company.majorShareholders.map((shareholder, index) => (
              <div key={index} className="shareholder-item">
                <div className="shareholder-info">
                  <strong>{shareholder.name}</strong>
                  <span className="shareholder-type">
                    {shareholder.type === 'institution' ? '🏢 Tổ chức' : '👤 Cá nhân'}
                  </span>
                </div>
                <div className="shareholder-ownership">
                  <div className="ownership-bar">
                    <div 
                      className="ownership-fill" 
                      style={{ width: `${shareholder.ownership}%` }}
                    ></div>
                  </div>
                  <span className="ownership-text">
                    {formatNumber(shareholder.shares)} CP ({shareholder.ownership}%)
                  </span>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Financial Summary */}
      {company.financials && (
        <div className="company-section">
          <h3 className="section-title">Tóm tắt tài chính</h3>
          <div className="financials-header">
            <span className="financials-period">{company.financials.quarter}</span>
            <span className="financials-date">
              Cập nhật: {new Date(company.financials.lastUpdate).toLocaleDateString('vi-VN')}
            </span>
          </div>
          <div className="financials-grid">
            <div className="financial-item">
              <div className="financial-label">Doanh thu</div>
              <div className="financial-value">{formatCurrency(company.financials.revenue)}</div>
            </div>
            <div className="financial-item">
              <div className="financial-label">Lợi nhuận</div>
              <div className="financial-value">{formatCurrency(company.financials.profit)}</div>
            </div>
            <div className="financial-item">
              <div className="financial-label">Tổng tài sản</div>
              <div className="financial-value">{formatCurrency(company.financials.assets)}</div>
            </div>
            <div className="financial-item">
              <div className="financial-label">Vốn chủ sở hữu</div>
              <div className="financial-value">{formatCurrency(company.financials.equity)}</div>
            </div>
            <div className="financial-item">
              <div className="financial-label">Biên lợi nhuận</div>
              <div className="financial-value">{company.financials.profitMargin}%</div>
            </div>
            <div className="financial-item">
              <div className="financial-label">Nợ/Vốn</div>
              <div className="financial-value">{company.financials.debtToEquity}</div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default CompanyInfo
