import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';
const AUTH_STORAGE_KEY = 'dashboard_basic_auth';

export const api = axios.create({ baseURL: API_BASE_URL });

export function setDashboardAuth(user, pass) {
  const token = btoa(`${user}:${pass}`);
  localStorage.setItem(AUTH_STORAGE_KEY, token);
}

export function clearDashboardAuth() {
  localStorage.removeItem(AUTH_STORAGE_KEY);
}

export function hasDashboardAuth() {
  return !!localStorage.getItem(AUTH_STORAGE_KEY);
}

export function getAuthHeader() {
  const token = localStorage.getItem(AUTH_STORAGE_KEY);
  if (!token) return null;
  return `Basic ${token}`;
}

api.interceptors.request.use((config) => {
  const auth = getAuthHeader();
  if (auth) {
    config.headers = config.headers || {};
    config.headers.Authorization = auth;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error?.response?.status === 401) {
      window.dispatchEvent(new Event('dashboard-auth-required'));
    }
    return Promise.reject(error);
  }
);

