import axios from 'axios';
import i18n from '../locales';
import { translateApiPayload } from './apiI18n';

const API_PREFIX = '/v1/api';

const normalizeBaseURL = (rawBaseURL) => {
  const trimmed = rawBaseURL.trim().replace(/\/+$/, '');
  if (!trimmed) {
    return API_PREFIX;
  }

  return trimmed.endsWith(API_PREFIX) ? trimmed : `${trimmed}${API_PREFIX}`;
};

// Determine API base URL
// Prefer explicit configuration; when not configured, use same-origin /v1/api,
// which is forwarded to the backend by Vite dev proxy or production Nginx reverse proxy.
const getBaseURL = () => {
  const configuredBaseURL = import.meta.env.VITE_API_BASE_URL;
  if (configuredBaseURL) {
    return normalizeBaseURL(configuredBaseURL);
  }

  return API_PREFIX;
};

const api = axios.create({
  baseURL: getBaseURL(),
  timeout: 10000,
});

// Request interceptor
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    // Add current team info
    // Only auto-add when caller hasn't explicitly set X-Current-Team
    const currentTeam = localStorage.getItem('current_team');
    if (currentTeam && !(config.headers && 'X-Current-Team' in config.headers)) {
      config.headers['X-Current-Team'] = currentTeam;
    }
    config.headers['Accept-Language'] = i18n.language || 'zh-CN';
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor
api.interceptors.response.use(
  (response) => {
    translateApiPayload(response.data);
    return response.data;
  },
  (error) => {
    if (error.response?.data) {
      translateApiPayload(error.response.data);
    }
    const errorCode = error.response?.data?.error_code;
    const isAuthError = error.response?.status === 401
      || errorCode === 'auth.missing_token'
      || errorCode === 'auth.invalid_token';
    // 401 error on login endpoint doesn't need redirect, let login page handle it
    if (isAuthError && !error.config.url.includes('/login')) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default api;
