import { useEffect, useRef } from 'react'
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

function StockChart({ data, symbol }) {
  const chartRef = useRef(null)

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
      <div className="chart-container">
        <Line ref={chartRef} data={chartData} options={options} />
      </div>
    </div>
  )
}

export default StockChart
