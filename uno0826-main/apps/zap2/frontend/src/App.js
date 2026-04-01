import React, { useEffect, useState } from 'react';
import { BrowserRouter as Router, Route, Routes } from 'react-router-dom';
import Header from './components/Header';
import Dashboard from './pages/Dashboard';
import Config from './pages/Config';
import ContactList from './pages/ContactList';
import Operations from './pages/Operations';
import { clearDashboardAuth, hasDashboardAuth, setDashboardAuth } from './lib/api';

const LoginScreen = ({ onLogin }) => {
  const [user, setUser] = useState(localStorage.getItem('dashboard_user_hint') || 'admin');
  const [pass, setPass] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!user || !pass) {
      setError('Informe usuario e senha.');
      return;
    }
    setLoading(true);
    setError('');
    localStorage.setItem('dashboard_user_hint', user);
    const ok = await onLogin(user, pass);
    if (!ok) {
      setError('Usuario ou senha invalidos.');
    }
    setLoading(false);
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-100 p-4">
      <div className="w-full max-w-md bg-white rounded-lg shadow-md p-6">
        <h1 className="text-2xl font-bold text-gray-800 mb-2">Login do Dashboard</h1>
        <p className="text-sm text-gray-500 mb-4">Use as credenciais configuradas no backend.</p>
        <form onSubmit={handleSubmit} className="space-y-3">
          <input
            type="text"
            className="w-full px-3 py-2 border border-gray-300 rounded"
            placeholder="Usuario"
            value={user}
            onChange={(e) => setUser(e.target.value)}
          />
          <input
            type="password"
            className="w-full px-3 py-2 border border-gray-300 rounded"
            placeholder="Senha"
            value={pass}
            onChange={(e) => setPass(e.target.value)}
          />
          {error && <p className="text-sm text-red-600">{error}</p>}
          <button
            className="w-full bg-blue-600 text-white py-2 rounded hover:bg-blue-700 disabled:opacity-60"
            type="submit"
            disabled={loading}
          >
            {loading ? 'Validando...' : 'Entrar'}
          </button>
        </form>
      </div>
    </div>
  );
};

function App() {
  const [authenticated, setAuthenticated] = useState(hasDashboardAuth());

  useEffect(() => {
    const onAuthRequired = () => {
      clearDashboardAuth();
      setAuthenticated(false);
    };
    window.addEventListener('dashboard-auth-required', onAuthRequired);
    return () => window.removeEventListener('dashboard-auth-required', onAuthRequired);
  }, []);

  const handleLogin = async (user, pass) => {
    const token = btoa(`${user}:${pass}`);
    const base = process.env.REACT_APP_API_URL || 'http://localhost:8080';
    try {
      const res = await fetch(`${base}/api/v1/system/status`, {
        headers: { Authorization: `Basic ${token}` },
      });
      if (!res.ok) {
        clearDashboardAuth();
        setAuthenticated(false);
        return false;
      }
    } catch (_err) {
      clearDashboardAuth();
      setAuthenticated(false);
      return false;
    }

    setDashboardAuth(user, pass);
    setAuthenticated(true);
    return true;
  };

  if (!authenticated) {
    return <LoginScreen onLogin={handleLogin} />;
  }

  return (
    <Router>
      <div className="min-h-screen bg-gray-100">
        <Header />
        <main className="container mx-auto px-4 py-6">
          <Routes>
            <Route path="/" element={<Dashboard />} />
            <Route path="/dashboard" element={<Dashboard />} />
            <Route path="/config" element={<Config />} />
            <Route path="/contacts" element={<ContactList />} />
            <Route path="/operations" element={<Operations />} />
          </Routes>
        </main>
      </div>
    </Router>
  );
}

export default App;
