import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor
api.interceptors.request.use(
  (config) => {
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor
api.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    if (error.response) {
      // Server responded with error
      console.error('API Error:', error.response.data);
    } else if (error.request) {
      // Request was made but no response
      console.error('Network Error:', error.request);
    } else {
      // Something else happened
      console.error('Error:', error.message);
    }
    return Promise.reject(error);
  }
);

export const stockAPI = {
  // Search stocks by query
  searchStocks: (query) => {
    return api.get('/stocks/search', { params: { q: query } });
  },

  // Get stock detail by symbol
  getStockDetail: (symbol) => {
    return api.get(`/stocks/${symbol}`);
  },

  // Get stock history
  getStockHistory: (symbol, from, to) => {
    return api.get(`/stocks/${symbol}/history`, {
      params: { from, to },
    });
  },

  // Get company information
  getCompanyInfo: (symbol) => {
    return api.get(`/companies/${symbol}`);
  },

  // Get all sectors
  getSectors: () => {
    return api.get('/sectors');
  },

  // Get stocks by sector
  getStocksBySector: (sector) => {
    return api.get(`/sectors/${sector}/stocks`);
  },

  // Health check
  healthCheck: () => {
    return api.get('/health');
  },
};

export default api;
