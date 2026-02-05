import axios from 'axios';

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Store API key in memory (will be set by AuthContext)
let currentApiKey: string | null = null;

export const setApiKey = (apiKey: string | null) => {
  currentApiKey = apiKey;
};

// Request interceptor to add API key
apiClient.interceptors.request.use((config) => {
  if (currentApiKey) {
    config.headers['X-API-Key'] = currentApiKey;
  }
  return config;
});

// Response interceptor for error handling
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Unauthorized - redirect to login
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default apiClient;
