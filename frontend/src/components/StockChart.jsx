import { useEffect, useRef, useState } from 'react'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js'
import { Line } from 'react-chartjs-2'
import './StockChart.css'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend
)

function StockChart({ data, symbol, onRefresh }) {
  const chartRef = useRef(null)
  const [autoRefresh, setAutoRefresh] = useState(false)
  const [lastUpdate, setLastUpdate] = useState(new Date())
  const [isRefreshing, setIsRefreshing] = useState(false)
  const intervalRef = useRef(null)

  // Auto-refresh effect
  useEffect(() => {
    if (autoRefresh && onRefresh) {
      // Initial update
      setLastUpdate(new Date())
      
      // Set interval for auto-refresh (every 30 seconds)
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
    } else {
      if (intervalRef.current) {
        clearInterval(intervalRef.current)
      }
    }
  }, [autoRefresh, onRefresh])

  const handleManualRefresh = async () => {
    if (onRefresh && !isRefreshing) {
      setIsRefreshing(true)
      await onRefresh()
      setLastUpdate(new Date())
      setIsRefreshing(false)
    }
  }

  const toggleAutoRefresh = () => {
    setAutoRefresh(!autoRefresh)
  }

  const formatLastUpdate = () => {
    const now = new Date()
    const diff = Math.floor((now - lastUpdate) / 1000) // seconds
    
    if (diff < 60) return `${diff}s trước`
    if (diff < 3600) return `${Math.floor(diff / 60)}m trước`
    return lastUpdate.toLocaleTimeString('vi-VN')
  }

  if (!data || !data.data || data.data.length === 0) {
    return <div className="chart-no-data">Không có dữ liệu biểu đồ</div>
  }

  const chartData = {
    labels: data.data.map(item => {
      const date = new Date(item.date)
      return date.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' })
    }),
    datasets: [
      {
        label: 'Giá đóng cửa',
        data: data.data.map(item => item.close),
        borderColor: 'rgb(37, 99, 235)',
        backgroundColor: 'rgba(37, 99, 235, 0.1)',
        borderWidth: 2,
        fill: true,
        tension: 0.4,
        pointRadius: 0,
        pointHoverRadius: 6,
      },
    ],
  }

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    interaction: {
      mode: 'index',
      intersect: false,
    },
    plugins: {
      legend: {
        display: false,
      },
      title: {
        display: false,
      },
      tooltip: {
        backgroundColor: 'rgba(0, 0, 0, 0.8)',
        padding: 12,
        titleFont: {
          size: 14,
          weight: 'bold',
        },
        bodyFont: {
          size: 13,
        },
        callbacks: {
          label: function(context) {
            const dataIndex = context.dataIndex
            const item = data.data[dataIndex]
            return [
              `Mở: ${item.open.toLocaleString('vi-VN')} đ`,
              `Cao: ${item.high.toLocaleString('vi-VN')} đ`,
              `Thấp: ${item.low.toLocaleString('vi-VN')} đ`,
              `Đóng: ${item.close.toLocaleString('vi-VN')} đ`,
              `KL: ${item.volume.toLocaleString('vi-VN')}`,
            ]
          },
        },
      },
    },
    scales: {
      x: {
        grid: {
          display: false,
        },
        ticks: {
          maxRotation: 0,
          autoSkipPadding: 20,
        },
      },
      y: {
        position: 'right',
        grid: {
          color: 'rgba(0, 0, 0, 0.05)',
        },
        ticks: {
          callback: function(value) {
            return value.toLocaleString('vi-VN')
          },
        },
      },
    },
  }

  return (
    <div className="stock-chart">
      <div className="chart-header">
        <div className="chart-controls">
          <button 
            className={`btn-refresh ${isRefreshing ? 'refreshing' : ''}`}
            onClick={handleManualRefresh}
            disabled={isRefreshing}
            title="Làm mới dữ liệu"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <path d="M21.5 2v6h-6M2.5 22v-6h6M2 11.5a10 10 0 0 1 18.8-4.3M22 12.5a10 10 0 0 1-18.8 4.2" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            {isRefreshing ? 'Đang tải...' : 'Làm mới'}
          </button>
          
          <button 
            className={`btn-auto-refresh ${autoRefresh ? 'active' : ''}`}
            onClick={toggleAutoRefresh}
            title={autoRefresh ? 'Tắt tự động làm mới' : 'Bật tự động làm mới (30s)'}
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <circle cx="12" cy="12" r="10" strokeWidth="2"/>
              <polyline points="12 6 12 12 16 14" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            {autoRefresh ? 'Tắt tự động' : 'Tự động làm mới'}
          </button>

          <span className="last-update">
            Cập nhật: {formatLastUpdate()}
            {autoRefresh && <span className="live-indicator">● LIVE</span>}
          </span>
        </div>
      </div>
      
      <div className="chart-container">
        <Line ref={chartRef} data={chartData} options={options} />
      </div>
    </div>
  )
}

export default StockChart
