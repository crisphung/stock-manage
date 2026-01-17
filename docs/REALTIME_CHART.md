# Real-time Chart Feature

## Overview

Chart component với auto-refresh capability để hiển thị dữ liệu real-time từ MarketStack API.

## Features

### 1. Manual Refresh
- Button "Làm mới" để fetch data mới ngay lập tức
- Icon spinning animation khi đang loading
- Disable button trong khi đang refresh

### 2. Auto-refresh Mode
- Toggle button "Tự động làm mới" để enable/disable
- Auto-refresh mỗi 30 giây
- Hiển thị "● LIVE" indicator khi đang active
- Tự động dừng khi component unmount

### 3. Last Update Timestamp
- Hiển thị thời gian cập nhật gần nhất
- Format: "Xs trước", "Xm trước", hoặc HH:MM:SS
- Auto-update khi có data mới

## Usage

### Component Props

```jsx
<StockChart 
  data={chartData}           // Chart data object
  symbol={stock.symbol}      // Stock symbol
  onRefresh={loadChartData}  // Callback function to refresh data
/>
```

### In Parent Component (StockDetail.jsx)

```jsx
const loadChartData = async () => {
  setLoading(true)
  try {
    const data = await stockAPI.getStockHistory(...)
    setChartData(data)
  } catch (err) {
    console.error(err)
  } finally {
    setLoading(false)
  }
}

// Pass onRefresh callback
<StockChart 
  data={chartData} 
  symbol={stock.symbol}
  onRefresh={loadChartData}
/>
```

## Implementation Details

### State Management

```jsx
const [autoRefresh, setAutoRefresh] = useState(false)
const [lastUpdate, setLastUpdate] = useState(new Date())
const [isRefreshing, setIsRefreshing] = useState(false)
const intervalRef = useRef(null)
```

### Auto-refresh Logic

```jsx
useEffect(() => {
  if (autoRefresh && onRefresh) {
    intervalRef.current = setInterval(async () => {
      setIsRefreshing(true)
      await onRefresh()
      setLastUpdate(new Date())
      setIsRefreshing(false)
    }, 30000) // 30 seconds

    return () => {
      if (intervalRef.current) {
        clearInterval(intervalRef.current)
      }
    }
  }
}, [autoRefresh, onRefresh])
```

### Manual Refresh

```jsx
const handleManualRefresh = async () => {
  if (onRefresh && !isRefreshing) {
    setIsRefreshing(true)
    await onRefresh()
    setLastUpdate(new Date())
    setIsRefreshing(false)
  }
}
```

## UI Components

### Controls Bar

```jsx
<div className="chart-controls">
  {/* Manual refresh button */}
  <button className="btn-refresh" onClick={handleManualRefresh}>
    <svg>...</svg>
    Làm mới
  </button>
  
  {/* Auto-refresh toggle */}
  <button className="btn-auto-refresh" onClick={toggleAutoRefresh}>
    <svg>...</svg>
    Tự động làm mới
  </button>

  {/* Last update info */}
  <span className="last-update">
    Cập nhật: {formatLastUpdate()}
    {autoRefresh && <span className="live-indicator">● LIVE</span>}
  </span>
</div>
```

## Styling

### CSS Classes

- `.chart-header` - Container cho controls
- `.chart-controls` - Flex container cho buttons
- `.btn-refresh` - Manual refresh button
- `.btn-refresh.refreshing` - Spinning animation
- `.btn-auto-refresh` - Toggle button
- `.btn-auto-refresh.active` - Active state (blue background)
- `.last-update` - Timestamp display
- `.live-indicator` - Red pulsing dot

### Animations

```css
/* Spinning refresh icon */
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* Pulsing live indicator */
@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}
```

## API Call Optimization

### Rate Limiting Considerations

MarketStack free tier: **100 requests/month**

**Auto-refresh interval calculation:**
- 30 seconds = 2 calls/minute
- 120 calls/hour
- **Recommended:** Enable only when actively viewing
- **Best practice:** Auto-disable after 5-10 minutes

### Optimization Strategies

**1. Smart Refresh**
```jsx
// Only refresh if tab is visible
useEffect(() => {
  const handleVisibilityChange = () => {
    if (document.hidden && autoRefresh) {
      setAutoRefresh(false)
    }
  }
  
  document.addEventListener('visibilitychange', handleVisibilityChange)
  return () => document.removeEventListener('visibilitychange', handleVisibilityChange)
}, [autoRefresh])
```

**2. Debounce Manual Refresh**
```jsx
const handleManualRefresh = debounce(async () => {
  // ... refresh logic
}, 1000) // Prevent rapid clicks
```

**3. Cache Strategy**
- Use MongoDB fallback when API quota exceeded
- Cache responses in localStorage
- Display cached data with warning

## Testing

### Test Cases

1. **Manual Refresh**
   - Click "Làm mới" button
   - Verify spinning animation
   - Check data updates

2. **Auto-refresh**
   - Enable "Tự động làm mới"
   - Wait 30 seconds
   - Verify automatic update

3. **Last Update**
   - Check timestamp format
   - Verify "X giây trước" updates

4. **LIVE Indicator**
   - Enable auto-refresh
   - Verify red pulsing dot appears

5. **Cleanup**
   - Navigate away from chart
   - Verify interval is cleared

### Example Test

```bash
# 1. Open frontend
http://localhost:3000

# 2. Search for stock (e.g., AAPL)
# 3. Click "Làm mới" - should update timestamp
# 4. Enable "Tự động làm mới" - should see LIVE indicator
# 5. Wait 30s - should auto-update
# 6. Check backend logs for API calls
docker logs stock-backend --tail 20
```

## Performance

### Memory Optimization

```jsx
// Clean up interval on unmount
useEffect(() => {
  return () => {
    if (intervalRef.current) {
      clearInterval(intervalRef.current)
    }
  }
}, [])
```

### Prevent Memory Leaks

- Clear interval when component unmounts
- Cancel pending requests when switching stocks
- Avoid storing large chart data in state

## Troubleshooting

### Auto-refresh not working

**Check 1:** onRefresh prop provided?
```jsx
<StockChart onRefresh={loadChartData} />
```

**Check 2:** Interval cleared properly?
```jsx
// Add console.log
useEffect(() => {
  console.log('Auto-refresh:', autoRefresh)
  // ...
}, [autoRefresh])
```

**Check 3:** API quota exceeded?
```bash
# Check backend logs
docker logs stock-backend | grep "MarketStack"
```

### Timestamp not updating

**Check:** setLastUpdate called after fetch?
```jsx
await onRefresh()
setLastUpdate(new Date())  // Must be after onRefresh
```

### Button styles not working

**Check:** CSS imported?
```jsx
import './StockChart.css'
```

**Check:** CSS variables defined?
```css
:root {
  --primary-color: #2563eb;
  --border-color: #e5e7eb;
  --card-bg: #ffffff;
}
```

## Future Enhancements

1. **WebSocket Support**
   - Real push updates (no polling)
   - Lower latency
   - Better for high-frequency data

2. **Configurable Interval**
   - User-adjustable refresh rate
   - Dropdown: 15s, 30s, 1m, 5m

3. **Smart Throttling**
   - Detect API quota usage
   - Auto-adjust interval
   - Warn when approaching limit

4. **Offline Mode**
   - Detect network status
   - Auto-disable when offline
   - Queue updates for when online

5. **Data Delta Updates**
   - Only fetch new data points
   - Append to existing chart
   - Reduce API calls

## Browser Compatibility

- ✅ Chrome 90+
- ✅ Firefox 88+
- ✅ Safari 14+
- ✅ Edge 90+
- ⚠️ IE11: Not supported (uses modern APIs)

## Mobile Considerations

- Responsive controls layout
- Touch-friendly button sizes (min 44x44px)
- Reduced refresh frequency on mobile (save data)
- Auto-disable when app backgrounded

---

**Note:** Auto-refresh tốn API quota. Sử dụng có ý thức để không vượt quá 100 requests/month của free tier.
