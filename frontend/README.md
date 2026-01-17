# Frontend README

## Cấu trúc dự án

```
frontend/
├── src/
│   ├── components/
│   │   ├── Header.jsx         # Header component
│   │   ├── SearchBar.jsx      # Tìm kiếm theo mã
│   │   ├── SectorFilter.jsx   # Tìm kiếm theo ngành
│   │   ├── StockDetail.jsx    # Chi tiết cổ phiếu
│   │   └── StockChart.jsx     # Biểu đồ
│   ├── services/
│   │   └── api.js             # API client
│   ├── App.jsx
│   ├── App.css
│   ├── main.jsx
│   └── index.css
├── index.html
├── package.json
├── vite.config.js
└── Dockerfile
```

## Scripts

```bash
# Development
npm run dev

# Build
npm run build

# Preview production build
npm run preview

# Lint
npm run lint
```

## Components

### SearchBar
Tìm kiếm cổ phiếu theo mã với auto-complete.

### SectorFilter
Lọc cổ phiếu theo ngành nghề.

### StockDetail
Hiển thị thông tin chi tiết cổ phiếu bao gồm:
- Giá hiện tại
- Thay đổi trong ngày
- Khối lượng giao dịch
- Vốn hóa thị trường
- Biểu đồ giá

### StockChart
Biểu đồ line chart với Chart.js, hỗ trợ nhiều timeframe.

## API Service

File `src/services/api.js` chứa tất cả API calls:

```javascript
import { stockAPI } from './services/api'

// Search
const results = await stockAPI.searchStocks('VNM')

// Get detail
const stock = await stockAPI.getStockDetail('VNM')

// Get history
const history = await stockAPI.getStockHistory('VNM', '2024-01-01', '2024-01-31')
```

## Styling

- CSS Modules cho component styles
- CSS Variables cho theming
- Responsive design với media queries

## Environment Variables

```env
VITE_API_URL=http://localhost:8080/api
```

## Build và Deploy

```bash
# Build for production
npm run build

# Deploy với nginx
# Copy dist/ folder to nginx html directory
```
