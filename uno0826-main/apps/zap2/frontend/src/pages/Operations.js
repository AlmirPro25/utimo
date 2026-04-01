import React, { useEffect, useState } from 'react';
import { api } from '../lib/api';

const Operations = () => {
  const [system, setSystem] = useState({ providers: {}, adapter: {} });
  const [session, setSession] = useState({ status: 'initializing', qrCodeDataUrl: '', headless: false });
  const [restarting, setRestarting] = useState(false);
  const [switchingMode, setSwitchingMode] = useState(false);
  const [error, setError] = useState('');

  const fetchData = async () => {
    try {
      const [sysRes, sessionRes] = await Promise.all([
        api.get('/api/v1/system/status'),
        api.get('/api/v1/system/adapter/session')
      ]);
      setSystem(sysRes.data || { providers: {}, adapter: {} });
      setSession(sessionRes.data || { status: 'offline', qrCodeDataUrl: '' });
      setError('');
    } catch (err) {
      setError('Falha ao buscar dados operacionais. Verifique autenticacao e adapter.');
      setSession({ status: 'offline', qrCodeDataUrl: '' });
    }
  };

  useEffect(() => {
    fetchData();
    const id = setInterval(fetchData, 7000);
    return () => clearInterval(id);
  }, []);

  const restartSession = async () => {
    setRestarting(true);
    try {
      await api.post('/api/v1/system/adapter/reset');
      await fetchData();
      setError('');
    } catch (_err) {
      setError('Nao foi possivel atualizar a sessao agora.');
    } finally {
      setRestarting(false);
    }
  };

  const switchMode = async () => {
    setSwitchingMode(true);
    try {
      const nextHeadless = !session.headless;
      await api.post('/api/v1/system/adapter/mode', { headless: nextHeadless });
      await fetchData();
      setError('');
    } catch (_err) {
      setError('Nao foi possivel trocar o modo do WhatsApp agora.');
    } finally {
      setSwitchingMode(false);
    }
  };

  return (
    <div className="p-4 md:p-8">
      <h1 className="text-3xl font-bold mb-6 text-gray-800">Operacoes do Sistema</h1>

      {error && <div className="mb-4 p-3 rounded bg-red-100 text-red-700 text-sm">{error}</div>}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white rounded-lg shadow-md p-6">
          <h2 className="text-xl font-semibold mb-4 text-gray-700">Providers IA</h2>
          {Object.entries(system.providers || {}).map(([name, p]) => (
            <div key={name} className="border rounded-md p-3 mb-3">
              <p className="font-semibold capitalize">{name}</p>
              <p className="text-sm text-gray-600">Ativo: {p.enabled ? 'Sim' : 'Nao'}</p>
              <p className="text-sm text-gray-600">Modelo: {p.model || '-'}</p>
              <p className="text-sm text-gray-600">API Key: {p.hasApiKey ? p.maskedKey : 'Nao configurada'}</p>
            </div>
          ))}
        </div>

        <div className="bg-white rounded-lg shadow-md p-6">
          <h2 className="text-xl font-semibold mb-4 text-gray-700">Sessao WhatsApp</h2>
          <p className="text-sm text-gray-600 mb-3">Status: <strong>{session.status}</strong></p>
          <p className="text-sm text-gray-600 mb-3">Modo: <strong>{session.headless ? 'Headless (oculto)' : 'Janela visivel'}</strong></p>
          {session.message && <p className="text-xs text-gray-500 mb-3">{session.message}</p>}

          <div className="flex gap-2 flex-wrap">
            <button
              onClick={restartSession}
              disabled={restarting}
              className="px-4 py-2 rounded bg-blue-600 text-white disabled:opacity-60"
            >
              {restarting ? 'Reiniciando...' : 'Reiniciar sessao'}
            </button>
            <button
              onClick={switchMode}
              disabled={switchingMode}
              className="px-4 py-2 rounded bg-gray-700 text-white disabled:opacity-60"
            >
              {switchingMode ? 'Aplicando...' : session.headless ? 'Abrir janela WhatsApp' : 'Modo headless'}
            </button>
          </div>

          <div className="mt-4">
            {session.qrCodeDataUrl ? (
              <img src={session.qrCodeDataUrl} alt="QR WhatsApp" className="w-64 h-64 border rounded" />
            ) : (
              <p className="text-sm text-gray-500">QR ainda nao disponivel.</p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};

export default Operations;
