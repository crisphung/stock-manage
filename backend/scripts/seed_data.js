// MongoDB Seed Data Script
// Run with: docker exec stock-mongodb mongosh stock_db /tmp/seed_data.js

// Insert Sectors
db.sectors.insertMany([
  {
    code: "banking",
    name: "Ngân hàng",
    nameEn: "Banking",
    description: "Ngành ngân hàng và dịch vụ tài chính",
    level: 1,
    icon: "bank",
    color: "#3b82f6",
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    code: "technology",
    name: "Công nghệ",
    nameEn: "Technology",
    description: "Công nghệ thông tin và viễn thông",
    level: 1,
    icon: "laptop",
    color: "#8b5cf6",
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    code: "real-estate",
    name: "Bất động sản",
    nameEn: "Real Estate",
    description: "Bất động sản và xây dựng",
    level: 1,
    icon: "building",
    color: "#f59e0b",
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    code: "energy",
    name: "Năng lượng",
    nameEn: "Energy",
    description: "Dầu khí và năng lượng",
    level: 1,
    icon: "zap",
    color: "#ef4444",
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    code: "retail",
    name: "Bán lẻ",
    nameEn: "Retail",
    description: "Bán lẻ và tiêu dùng",
    level: 1,
    icon: "shopping-cart",
    color: "#10b981",
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    code: "manufacturing",
    name: "Sản xuất",
    nameEn: "Manufacturing",
    description: "Sản xuất và công nghiệp",
    level: 1,
    icon: "package",
    color: "#6366f1",
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  }
])

// Get sector IDs for reference
var bankingSector = db.sectors.findOne({code: "banking"})
var techSector = db.sectors.findOne({code: "technology"})
var realEstateSector = db.sectors.findOne({code: "real-estate"})
var manufacturingSector = db.sectors.findOne({code: "manufacturing"})
var retailSector = db.sectors.findOne({code: "retail"})

// Insert Sample Stocks
db.stocks.insertMany([
  {
    symbol: "VNM",
    name: "Vinamilk",
    nameEn: "Vietnam Dairy Products",
    exchange: "HOSE",
    sectorId: manufacturingSector._id,
    currentPrice: 82500,
    openPrice: 81000,
    highPrice: 83000,
    lowPrice: 80500,
    closePrice: 82500,
    change: 1500,
    changePercent: 1.85,
    volume: 2500000,
    value: 206250000000,
    totalVolume: 1500000000,
    marketCap: 150000000000000,
    eps: 5230,
    pe: 15.78,
    pb: 4.2,
    roe: 26.5,
    referencePrice: 81000,
    ceilingPrice: 84600,
    floorPrice: 77400,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "FPT",
    name: "FPT Corporation",
    nameEn: "FPT Corporation",
    exchange: "HOSE",
    sectorId: techSector._id,
    currentPrice: 95200,
    openPrice: 96000,
    highPrice: 96500,
    lowPrice: 94800,
    closePrice: 95200,
    change: -800,
    changePercent: -0.83,
    volume: 1800000,
    value: 171360000000,
    totalVolume: 1200000000,
    marketCap: 120000000000000,
    eps: 4800,
    pe: 19.83,
    pb: 5.1,
    roe: 25.7,
    referencePrice: 96000,
    ceilingPrice: 100800,
    floorPrice: 91200,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "VCB",
    name: "Vietcombank",
    nameEn: "Joint Stock Commercial Bank for Foreign Trade of Vietnam",
    exchange: "HOSE",
    sectorId: bankingSector._id,
    currentPrice: 98500,
    openPrice: 96200,
    highPrice: 99000,
    lowPrice: 96000,
    closePrice: 98500,
    change: 2300,
    changePercent: 2.39,
    volume: 3200000,
    value: 315200000000,
    totalVolume: 2500000000,
    marketCap: 250000000000000,
    eps: 8900,
    pe: 11.07,
    pb: 2.8,
    roe: 25.3,
    referencePrice: 96200,
    ceilingPrice: 101010,
    floorPrice: 91390,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "VHM",
    name: "Vinhomes",
    nameEn: "Vinhomes Joint Stock Company",
    exchange: "HOSE",
    sectorId: realEstateSector._id,
    currentPrice: 45800,
    openPrice: 47000,
    highPrice: 47200,
    lowPrice: 45500,
    closePrice: 45800,
    change: -1200,
    changePercent: -2.55,
    volume: 4500000,
    value: 206100000000,
    totalVolume: 3900000000,
    marketCap: 180000000000000,
    eps: 3200,
    pe: 14.31,
    pb: 3.5,
    roe: 24.4,
    referencePrice: 47000,
    ceilingPrice: 49350,
    floorPrice: 44650,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "HPG",
    name: "Hoa Phat Group",
    nameEn: "Hoa Phat Group Joint Stock Company",
    exchange: "HOSE",
    sectorId: manufacturingSector._id,
    currentPrice: 28300,
    openPrice: 27800,
    highPrice: 28500,
    lowPrice: 27700,
    closePrice: 28300,
    change: 500,
    changePercent: 1.80,
    volume: 5600000,
    value: 158480000000,
    totalVolume: 3300000000,
    marketCap: 95000000000000,
    eps: 2800,
    pe: 10.11,
    pb: 1.8,
    roe: 17.8,
    referencePrice: 27800,
    ceilingPrice: 29190,
    floorPrice: 26410,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "MBB",
    name: "MB Bank",
    nameEn: "Military Commercial Joint Stock Bank",
    exchange: "HOSE",
    sectorId: bankingSector._id,
    currentPrice: 26800,
    openPrice: 26500,
    highPrice: 27000,
    lowPrice: 26400,
    closePrice: 26800,
    change: 300,
    changePercent: 1.13,
    volume: 2100000,
    value: 56280000000,
    totalVolume: 3100000000,
    marketCap: 85000000000000,
    eps: 3400,
    pe: 7.88,
    pb: 1.5,
    roe: 19.0,
    referencePrice: 26500,
    ceilingPrice: 27825,
    floorPrice: 25175,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "VIC",
    name: "Vingroup",
    nameEn: "Vingroup Joint Stock Company",
    exchange: "HOSE",
    sectorId: realEstateSector._id,
    currentPrice: 42500,
    openPrice: 40700,
    highPrice: 42800,
    lowPrice: 40500,
    closePrice: 42500,
    change: 1800,
    changePercent: 4.42,
    volume: 3800000,
    value: 161500000000,
    totalVolume: 4600000000,
    marketCap: 200000000000000,
    eps: 2100,
    pe: 20.24,
    pb: 2.9,
    roe: 14.3,
    referencePrice: 40700,
    ceilingPrice: 42735,
    floorPrice: 38665,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "MSN",
    name: "Masan Group",
    nameEn: "Masan Group Corporation",
    exchange: "HOSE",
    sectorId: retailSector._id,
    currentPrice: 68200,
    openPrice: 68700,
    highPrice: 69000,
    lowPrice: 67800,
    closePrice: 68200,
    change: -500,
    changePercent: -0.73,
    volume: 1500000,
    value: 102300000000,
    totalVolume: 1600000000,
    marketCap: 110000000000000,
    eps: 3900,
    pe: 17.49,
    pb: 3.2,
    roe: 18.3,
    referencePrice: 68700,
    ceilingPrice: 72135,
    floorPrice: 65265,
    status: "active",
    tradingDate: new Date(),
    lastUpdate: new Date(),
    createdAt: new Date(),
    updatedAt: new Date()
  }
])

print("Sample data inserted successfully!")
print("Collections created:")
print("- sectors: " + db.sectors.countDocuments())
print("- stocks: " + db.stocks.countDocuments())

// Insert Sample Companies
db.companies.insertMany([
  {
    symbol: "VNM",
    companyName: "Công ty Cổ phần Sữa Việt Nam",
    companyNameEn: "Vietnam Dairy Products Joint Stock Company",
    shortName: "Vinamilk",
    taxCode: "0300588569",
    establishedDate: new Date("1976-01-20"),
    address: {
      street: "10 Tân Trào, Phường Tân Phú",
      ward: "Tân Phú",
      district: "Quận 7",
      city: "TP. Hồ Chí Minh",
      country: "Việt Nam"
    },
    contact: {
      phone: "+84 28 54 155 555",
      fax: "+84 28 54 161 394",
      email: "ir@vinamilk.com.vn",
      website: "https://www.vinamilk.com.vn"
    },
    industry: {
      primary: "Sản xuất sữa và các sản phẩm từ sữa",
      icbCode: "3577",
      icbName: "Food Producers"
    },
    capital: {
      charteredCapital: 15100000000000,
      totalShares: 1510000000,
      outstandingShares: 1500000000,
      parValue: 10000
    },
    management: [
      {
        name: "Mai Kiều Liên",
        position: "Chủ tịch HĐQT",
        startDate: new Date("2015-01-01"),
        shares: 5000000,
        ownership: 0.33
      }
    ],
    majorShareholders: [
      {
        name: "SCIC",
        type: "institution",
        shares: 545000000,
        ownership: 36.07,
        asOfDate: new Date("2025-12-31")
      },
      {
        name: "F&N Dairy Investments",
        type: "institution",
        shares: 140000000,
        ownership: 9.27,
        asOfDate: new Date("2025-12-31")
      }
    ],
    financials: {
      lastUpdate: new Date("2025-10-30"),
      quarter: "Q3/2025",
      revenue: 15800000000000,
      profit: 7850000000000,
      assets: 45000000000000,
      equity: 30000000000000,
      debt: 12000000000000,
      profitMargin: 49.7,
      debtToEquity: 0.4
    },
    description: {
      vi: "Vinamilk là công ty sữa hàng đầu Việt Nam, với hơn 45 năm kinh nghiệm trong ngành sản xuất và kinh doanh sữa. Công ty sở hữu mạng lưới trang trại bò sữa công nghệ cao và hệ thống nhà máy hiện đại.",
      en: "Vinamilk is Vietnam's leading dairy company with over 45 years of experience in dairy production and business."
    },
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  },
  {
    symbol: "FPT",
    companyName: "Công ty Cổ phần FPT",
    companyNameEn: "FPT Corporation",
    shortName: "FPT",
    taxCode: "0100109106",
    establishedDate: new Date("1988-09-13"),
    address: {
      street: "Tầng 22, Toà nhà Keangnam Hanoi Landmark",
      ward: "Phường Mễ Trì",
      district: "Quận Nam Từ Liêm",
      city: "Hà Nội",
      country: "Việt Nam"
    },
    contact: {
      phone: "+84 24 7300 8866",
      fax: "+84 24 3787 7604",
      email: "ir@fpt.com.vn",
      website: "https://www.fpt.com.vn"
    },
    industry: {
      primary: "Công nghệ thông tin và viễn thông",
      icbCode: "9576",
      icbName: "Software & Computer Services"
    },
    capital: {
      charteredCapital: 12600000000000,
      totalShares: 1260000000,
      outstandingShares: 1250000000,
      parValue: 10000
    },
    financials: {
      lastUpdate: new Date("2025-10-30"),
      quarter: "Q3/2025",
      revenue: 42000000000000,
      profit: 8500000000000,
      assets: 65000000000000,
      equity: 38000000000000,
      profitMargin: 20.2,
      debtToEquity: 0.71
    },
    description: {
      vi: "FPT Corporation là tập đoàn công nghệ hàng đầu Việt Nam, hoạt động trong 3 lĩnh vực chính: Dịch vụ công nghệ, Viễn thông và Giáo dục.",
      en: "FPT Corporation is Vietnam's leading technology group operating in three main areas: Technology Services, Telecommunications, and Education."
    },
    status: "active",
    createdAt: new Date(),
    updatedAt: new Date()
  }
])

print("- companies: " + db.companies.countDocuments())

// Generate historical stock prices (last 365 days)
function generateStockPrices(symbol, basePrice, volatility) {
  var prices = [];
  var currentDate = new Date();
  var currentPrice = basePrice;
  
  for (var i = 365; i >= 0; i--) {
    var date = new Date();
    date.setDate(currentDate.getDate() - i);
    
    // Skip weekends
    if (date.getDay() === 0 || date.getDay() === 6) {
      continue;
    }
    
    // Random price movement
    var changePercent = (Math.random() - 0.5) * volatility;
    var change = currentPrice * changePercent;
    currentPrice += change;
    
    var open = currentPrice * (1 + (Math.random() - 0.5) * 0.02);
    var high = Math.max(open, currentPrice) * (1 + Math.random() * 0.015);
    var low = Math.min(open, currentPrice) * (1 - Math.random() * 0.015);
    var close = currentPrice;
    var volume = Math.floor(Math.random() * 3000000) + 500000;
    
    prices.push({
      symbol: symbol,
      date: date,
      open: Math.round(open),
      high: Math.round(high),
      low: Math.round(low),
      close: Math.round(close),
      volume: volume,
      value: Math.round(close * volume),
      createdAt: new Date(),
      updatedAt: new Date()
    });
  }
  
  return prices;
}

// Insert historical prices for all stocks
print("\nInserting historical stock prices...")

var stockSymbols = [
  {symbol: "VNM", basePrice: 82000, volatility: 0.03},
  {symbol: "FPT", basePrice: 95000, volatility: 0.04},
  {symbol: "VCB", basePrice: 95000, volatility: 0.035},
  {symbol: "VHM", basePrice: 47000, volatility: 0.045},
  {symbol: "HPG", basePrice: 28000, volatility: 0.04},
  {symbol: "MBB", basePrice: 26500, volatility: 0.035},
  {symbol: "VIC", basePrice: 41000, volatility: 0.05},
  {symbol: "MSN", basePrice: 78000, volatility: 0.04}
];

stockSymbols.forEach(function(stock) {
  var prices = generateStockPrices(stock.symbol, stock.basePrice, stock.volatility);
  db.stock_prices.insertMany(prices);
  print("- " + stock.symbol + ": " + prices.length + " price points");
});

print("\nAll data inserted successfully!")
print("Final counts:")
print("- sectors: " + db.sectors.countDocuments())
print("- stocks: " + db.stocks.countDocuments())
print("- companies: " + db.companies.countDocuments())
print("- stock_prices: " + db.stock_prices.countDocuments())
