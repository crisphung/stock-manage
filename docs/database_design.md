# MongoDB Database Design - Stock Information System

## Collections Overview

```
stock_db/
├── stocks              # Thông tin cổ phiếu cơ bản
├── companies           # Thông tin công ty chi tiết
├── stock_prices        # Giá lịch sử theo ngày
├── sectors             # Danh sách ngành nghề
└── trading_sessions    # Phiên giao dịch
```

## Collection Schemas

### 1. stocks (Cổ phiếu)

```javascript
{
  _id: ObjectId,
  symbol: "VNM",                    // Mã chứng khoán (unique index)
  name: "Vinamilk",                 // Tên công ty
  nameEn: "Vietnam Dairy Products", // Tên tiếng Anh
  exchange: "HOSE",                 // Sàn giao dịch: HOSE, HNX, UPCOM
  sectorId: ObjectId,               // Reference to sectors collection
  companyId: ObjectId,              // Reference to companies collection
  
  // Thông tin giao dịch hiện tại
  currentPrice: 82500,              // Giá hiện tại (VND)
  openPrice: 81000,
  highPrice: 83000,
  lowPrice: 80500,
  closePrice: 82500,
  
  // Thay đổi
  change: 1500,                     // Thay đổi giá (VND)
  changePercent: 1.85,              // % thay đổi
  
  // Khối lượng & giá trị
  volume: 2500000,                  // Khối lượng giao dịch
  value: 206250000000,              // Giá trị giao dịch (VND)
  totalVolume: 1500000000,          // Tổng KL đang lưu hành
  
  // Vốn hóa & chỉ số
  marketCap: 150000000000000,       // Vốn hóa thị trường (VND)
  eps: 5230,                        // Thu nhập trên mỗi cổ phiếu
  pe: 15.78,                        // P/E ratio
  pb: 4.2,                          // P/B ratio
  roe: 26.5,                        // Return on Equity (%)
  
  // Giá tham chiếu & biên độ
  referencePrice: 81000,
  ceilingPrice: 84600,              // Giá trần
  floorPrice: 77400,                // Giá sàn
  
  // Trạng thái
  status: "active",                 // active, suspended, delisted
  isin: "VN000000VNM6",            // Mã ISIN
  
  // Timestamps
  tradingDate: ISODate("2026-01-17T00:00:00Z"),
  lastUpdate: ISODate("2026-01-17T15:30:00Z"),
  createdAt: ISODate("2020-01-01T00:00:00Z"),
  updatedAt: ISODate("2026-01-17T15:30:00Z")
}
```

**Indexes:**
```javascript
db.stocks.createIndex({ symbol: 1 }, { unique: true })
db.stocks.createIndex({ exchange: 1, status: 1 })
db.stocks.createIndex({ sectorId: 1 })
db.stocks.createIndex({ tradingDate: -1 })
db.stocks.createIndex({ marketCap: -1 })
db.stocks.createIndex({ "name": "text", "nameEn": "text" })
```

---

### 2. companies (Công ty)

```javascript
{
  _id: ObjectId,
  symbol: "VNM",                    // Mã chứng khoán
  companyName: "Công ty Cổ phần Sữa Việt Nam",
  companyNameEn: "Vietnam Dairy Products Joint Stock Company",
  shortName: "Vinamilk",
  
  // Thông tin đăng ký
  taxCode: "0300588569",
  businessCode: "0300588569",
  registrationNumber: "0300588569",
  establishedDate: ISODate("1976-01-20T00:00:00Z"),
  
  // Địa chỉ & liên hệ
  address: {
    street: "10 Tân Trào, Phường Tân Phú",
    ward: "Tân Phú",
    district: "Quận 7",
    city: "TP. Hồ Chí Minh",
    country: "Việt Nam",
    zipCode: "700000"
  },
  
  // Thông tin liên lạc
  contact: {
    phone: "+84 28 54 155 555",
    fax: "+84 28 54 161 394",
    email: "ir@vinamilk.com.vn",
    website: "https://www.vinamilk.com.vn",
    investorRelations: "ir@vinamilk.com.vn"
  },
  
  // Ngành nghề
  industry: {
    primary: "Sản xuất sữa và các sản phẩm từ sữa",
    secondary: ["Thực phẩm", "Đồ uống"],
    icbCode: "3577",
    icbName: "Food Producers"
  },
  
  // Ban lãnh đạo
  management: [
    {
      name: "Mai Kiều Liên",
      position: "Chủ tịch HĐQT",
      startDate: ISODate("2015-01-01T00:00:00Z"),
      shares: 5000000,
      ownership: 0.33
    }
  ],
  
  // Cổ đông lớn
  majorShareholders: [
    {
      name: "SCIC",
      type: "institution",
      shares: 545000000,
      ownership: 36.07,
      asOfDate: ISODate("2025-12-31T00:00:00Z")
    },
    {
      name: "F&N Dairy Investments",
      type: "institution",
      shares: 140000000,
      ownership: 9.27,
      asOfDate: ISODate("2025-12-31T00:00:00Z")
    }
  ],
  
  // Vốn điều lệ & cổ phiếu
  capital: {
    charteredCapital: 15100000000000,  // Vốn điều lệ (VND)
    totalShares: 1510000000,           // Tổng số cổ phiếu
    listedShares: 1510000000,          // CP niêm yết
    outstandingShares: 1500000000,     // CP lưu hành
    treasuryShares: 10000000,          // CP quỹ
    parValue: 10000                    // Mệnh giá
  },
  
  // Thông tin tài chính (tóm tắt)
  financials: {
    lastUpdate: ISODate("2025-10-30T00:00:00Z"),
    quarter: "Q3/2025",
    revenue: 15800000000000,           // Doanh thu (VND)
    profit: 7850000000000,             // Lợi nhuận sau thuế
    assets: 45000000000000,            // Tổng tài sản
    equity: 30000000000000,            // Vốn chủ sở hữu
    debt: 12000000000000,              // Nợ phải trả
    profitMargin: 49.7,                // Biên lợi nhuận (%)
    debtToEquity: 0.4                  // Tỷ lệ nợ/vốn
  },
  
  // Mô tả
  description: {
    vi: "Vinamilk là công ty sữa hàng đầu Việt Nam...",
    en: "Vinamilk is Vietnam's leading dairy company..."
  },
  
  // Logo & hình ảnh
  media: {
    logo: "https://s3.stockinfo.vn/logos/VNM.png",
    images: [
      "https://s3.stockinfo.vn/companies/VNM/img1.jpg"
    ]
  },
  
  // Metadata
  status: "active",
  createdAt: ISODate("2020-01-01T00:00:00Z"),
  updatedAt: ISODate("2026-01-17T00:00:00Z")
}
```

**Indexes:**
```javascript
db.companies.createIndex({ symbol: 1 }, { unique: true })
db.companies.createIndex({ taxCode: 1 })
db.companies.createIndex({ "industry.primary": 1 })
db.companies.createIndex({ "companyName": "text", "companyNameEn": "text" })
```

---

### 3. stock_prices (Giá lịch sử)

```javascript
{
  _id: ObjectId,
  symbol: "VNM",
  date: ISODate("2026-01-17T00:00:00Z"),
  
  // OHLC
  open: 81000,
  high: 83000,
  low: 80500,
  close: 82500,
  
  // Khối lượng & giá trị
  volume: 2500000,
  value: 206250000000,
  
  // Giá điều chỉnh (adjusted cho chia cổ tức, tách cổ phiếu)
  adjustedClose: 82500,
  
  // Thông tin phiên
  referencePrice: 81000,
  ceilingPrice: 84600,
  floorPrice: 77400,
  
  // Giao dịch khớp lệnh
  totalTrades: 2580,
  
  // Giá đặt mua/bán
  bid: {
    price1: 82400, volume1: 15000,
    price2: 82300, volume2: 20000,
    price3: 82200, volume3: 25000
  },
  ask: {
    price1: 82600, volume1: 18000,
    price2: 82700, volume2: 22000,
    price3: 82800, volume3: 28000
  },
  
  // Foreign trading (khối ngoại)
  foreign: {
    buyVolume: 125000,
    buyValue: 10312500000,
    sellVolume: 98000,
    sellValue: 8085000000,
    netVolume: 27000,
    currentOwnership: 23.5,    // % sở hữu nước ngoài
    roomRemaining: 26.5        // % room còn lại
  },
  
  // Proprietary trading (tự doanh)
  proprietary: {
    buyVolume: 85000,
    sellVolume: 72000,
    netVolume: 13000
  },
  
  createdAt: ISODate("2026-01-17T15:30:00Z")
}
```

**Indexes:**
```javascript
db.stock_prices.createIndex({ symbol: 1, date: -1 }, { unique: true })
db.stock_prices.createIndex({ date: -1 })
db.stock_prices.createIndex({ symbol: 1, date: 1 })
```

---

### 4. sectors (Ngành nghề)

```javascript
{
  _id: ObjectId,
  code: "banking",
  name: "Ngân hàng",
  nameEn: "Banking",
  description: "Ngành ngân hàng và dịch vụ tài chính",
  parentId: null,                    // For hierarchical structure
  level: 1,                          // 1: Industry, 2: Sector, 3: Sub-sector
  
  // Thống kê
  stats: {
    totalStocks: 28,
    totalMarketCap: 850000000000000,
    avgPE: 12.5,
    avgPB: 1.8
  },
  
  // Icon & màu sắc
  icon: "bank",
  color: "#3b82f6",
  
  status: "active",
  createdAt: ISODate("2020-01-01T00:00:00Z"),
  updatedAt: ISODate("2026-01-17T00:00:00Z")
}
```

**Indexes:**
```javascript
db.sectors.createIndex({ code: 1 }, { unique: true })
db.sectors.createIndex({ parentId: 1 })
```

---

### 5. trading_sessions (Phiên giao dịch)

```javascript
{
  _id: ObjectId,
  date: ISODate("2026-01-17T00:00:00Z"),
  exchange: "HOSE",
  
  // Chỉ số
  indices: {
    vnIndex: {
      value: 1245.67,
      change: 8.45,
      changePercent: 0.68,
      volume: 645000000,
      value: 18500000000000
    },
    vn30: {
      value: 1350.23,
      change: 12.34,
      changePercent: 0.92,
      volume: 245000000,
      value: 9800000000000
    }
  },
  
  // Thống kê phiên
  stats: {
    totalStocks: 394,
    advances: 215,      // Mã tăng
    declines: 132,      // Mã giảm
    noChange: 47,       // Mã đứng giá
    ceiling: 12,        // Mã trần
    floor: 8,           // Mã sàn
    
    totalVolume: 645000000,
    totalValue: 18500000000000,
    totalTrades: 125840
  },
  
  // Giao dịch khối ngoại
  foreignTrading: {
    buyVolume: 15000000,
    sellVolume: 18500000,
    netVolume: -3500000,
    buyValue: 1250000000000,
    sellValue: 1480000000000,
    netValue: -230000000000
  },
  
  status: "closed",
  sessionStart: ISODate("2026-01-17T02:00:00Z"),
  sessionEnd: ISODate("2026-01-17T08:00:00Z"),
  createdAt: ISODate("2026-01-17T08:05:00Z")
}
```

**Indexes:**
```javascript
db.trading_sessions.createIndex({ date: -1, exchange: 1 }, { unique: true })
```

---

## Query Examples

### 1. Tìm kiếm cổ phiếu theo mã hoặc tên
```javascript
db.stocks.find({
  $or: [
    { symbol: /VNM/i },
    { name: /vinamilk/i }
  ],
  status: "active"
})
```

### 2. Lấy top cổ phiếu theo vốn hóa
```javascript
db.stocks.find({ status: "active" })
  .sort({ marketCap: -1 })
  .limit(10)
```

### 3. Lấy lịch sử giá 30 ngày
```javascript
db.stock_prices.find({
  symbol: "VNM",
  date: {
    $gte: ISODate("2025-12-18T00:00:00Z"),
    $lte: ISODate("2026-01-17T00:00:00Z")
  }
}).sort({ date: 1 })
```

### 4. Thống kê ngành
```javascript
db.stocks.aggregate([
  { $match: { status: "active" } },
  { $lookup: {
      from: "sectors",
      localField: "sectorId",
      foreignField: "_id",
      as: "sector"
  }},
  { $unwind: "$sector" },
  { $group: {
      _id: "$sector.name",
      count: { $sum: 1 },
      totalMarketCap: { $sum: "$marketCap" },
      avgPE: { $avg: "$pe" }
  }},
  { $sort: { totalMarketCap: -1 } }
])
```

### 5. Tìm cổ phiếu có khối ngoại mua ròng
```javascript
db.stock_prices.find({
  date: ISODate("2026-01-17T00:00:00Z"),
  "foreign.netVolume": { $gt: 0 }
}).sort({ "foreign.netVolume": -1 })
```

---

## Performance Optimization

### 1. Sharding Strategy
```javascript
// Shard by symbol for stock_prices (time-series data)
sh.shardCollection("stock_db.stock_prices", { symbol: 1, date: 1 })
```

### 2. TTL Index (Auto-delete old data)
```javascript
// Delete stock_prices older than 5 years
db.stock_prices.createIndex(
  { createdAt: 1 },
  { expireAfterSeconds: 157680000 }
)
```

### 3. Aggregation Pipeline Optimization
- Use `$match` early in pipeline
- Create appropriate indexes
- Use `$project` to limit fields

---

## Backup & Recovery

### Daily Backup
```bash
mongodump --db stock_db --out /backup/$(date +%Y%m%d)
```

### Point-in-time Recovery
```bash
mongorestore --db stock_db /backup/20260117
```
