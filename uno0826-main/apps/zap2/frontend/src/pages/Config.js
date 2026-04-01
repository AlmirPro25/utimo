import React, { useState, useEffect } from 'react';
import { api } from '../lib/api';

const emptyProvider = { enabled: false, model: '', apiKey: '' };
const codexModels = [
    'gpt-5.4-mini',
    'gpt-5.4',
    'gpt-5.3-codex',
    'gpt-5.2-codex',
    'gpt-5.2',
    'gpt-5.1-codex-max',
    'gpt-5.1-codex-mini',
];

const Config = () => {
    const [config, setConfig] = useState({
        communicationStyle: '',
        forbiddenTerms: [],
        responseLength: 150,
        proactiveInterval: '*/30 * * * *',
        aiProviders: {
            gemini: { ...emptyProvider },
            openai: { ...emptyProvider },
            nvidia: { ...emptyProvider },
            codex: { ...emptyProvider, enabled: true, model: 'gpt-5.4-mini' },
        },
    });
    const [loading, setLoading] = useState(false);
    const [saveStatus, setSaveStatus] = useState('');

    useEffect(() => {
        const fetchConfig = async () => {
            try {
                const response = await api.get('/api/v1/agent/config');
                setConfig(response.data);
            } catch (error) {
                console.error('Falha ao buscar configuracoes:', error);
            }
        };
        fetchConfig();
    }, []);

    const handleChange = (e) => {
        const { name, value } = e.target;
        setConfig((prev) => ({ ...prev, [name]: value }));
    };

    const handleForbiddenTermsChange = (e) => {
        const value = e.target.value.split(',').map((term) => term.trim()).filter(Boolean);
        setConfig((prev) => ({ ...prev, forbiddenTerms: value }));
    };

    const handleProviderChange = (provider, field, value) => {
        setConfig((prev) => ({
            ...prev,
            aiProviders: {
                ...prev.aiProviders,
                [provider]: {
                    ...prev.aiProviders[provider],
                    [field]: value,
                },
            },
        }));
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setSaveStatus('');

        try {
            const response = await api.patch('/api/v1/agent/config', config);
            setConfig(response.data);
            setSaveStatus('Configuracoes salvas com sucesso.');
        } catch (error) {
            setSaveStatus(`Erro ao salvar: ${error.message}`);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="p-4 md:p-8">
            <h1 className="text-3xl font-bold mb-6 text-gray-800">Configuracao do Agente IA</h1>
            <div className="bg-white p-6 rounded-lg shadow-md max-w-3xl">
                <form onSubmit={handleSubmit}>
                    <div className="mb-4">
                        <label className="block text-gray-700 font-bold mb-2">Estilo de Comunicacao</label>
                        <textarea
                            name="communicationStyle"
                            value={config.communicationStyle || ''}
                            onChange={handleChange}
                            className="w-full px-3 py-2 border border-gray-300 rounded-lg"
                            rows="4"
                        />
                    </div>

                    <div className="mb-4">
                        <label className="block text-gray-700 font-bold mb-2">Termos Proibidos</label>
                        <input
                            type="text"
                            name="forbiddenTerms"
                            value={config.forbiddenTerms ? config.forbiddenTerms.join(', ') : ''}
                            onChange={handleForbiddenTermsChange}
                            className="w-full px-3 py-2 border border-gray-300 rounded-lg"
                        />
                    </div>

                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
                        <div>
                            <label className="block text-gray-700 font-bold mb-2">Tamanho max. resposta</label>
                            <input
                                type="number"
                                name="responseLength"
                                value={config.responseLength || 150}
                                onChange={handleChange}
                                className="w-full px-3 py-2 border border-gray-300 rounded-lg"
                                min="10"
                                max="500"
                            />
                        </div>
                        <div>
                            <label className="block text-gray-700 font-bold mb-2">Intervalo proativo (CRON)</label>
                            <input
                                type="text"
                                name="proactiveInterval"
                                value={config.proactiveInterval || ''}
                                onChange={handleChange}
                                className="w-full px-3 py-2 border border-gray-300 rounded-lg"
                            />
                        </div>
                    </div>

                    <h2 className="text-xl font-semibold text-gray-800 mb-3">Providers IA</h2>
                    <ProviderCard title="Gemini" providerKey="gemini" data={config.aiProviders?.gemini || emptyProvider} onChange={handleProviderChange} />
                    <ProviderCard title="OpenAI" providerKey="openai" data={config.aiProviders?.openai || emptyProvider} onChange={handleProviderChange} />
                    <ProviderCard title="NVIDIA" providerKey="nvidia" data={config.aiProviders?.nvidia || emptyProvider} onChange={handleProviderChange} />
                    <ProviderCard
                        title="Codex CLI OAuth"
                        providerKey="codex"
                        data={config.aiProviders?.codex || emptyProvider}
                        onChange={handleProviderChange}
                        modelOptions={codexModels}
                        hideApiKey
                    />

                    <button
                        type="submit"
                        className={`w-full mt-4 py-2 px-4 rounded-lg text-white font-semibold ${loading ? 'bg-blue-400 cursor-not-allowed' : 'bg-green-600 hover:bg-green-700'}`}
                        disabled={loading}
                    >
                        {loading ? 'Salvando...' : 'Salvar Configuracoes'}
                    </button>

                    {saveStatus && (
                        <p className={`mt-4 text-center ${saveStatus.includes('Erro') ? 'text-red-500' : 'text-green-600'}`}>
                            {saveStatus}
                        </p>
                    )}
                </form>
            </div>
        </div>
    );
};

const ProviderCard = ({ title, providerKey, data, onChange, modelOptions = null, hideApiKey = false }) => (
    <div className="border rounded-lg p-4 mb-4 bg-gray-50">
        <div className="flex items-center justify-between mb-3">
            <h3 className="font-semibold text-gray-800">{title}</h3>
            <label className="text-sm text-gray-700 flex items-center gap-2">
                <input
                    type="checkbox"
                    checked={!!data.enabled}
                    onChange={(e) => onChange(providerKey, 'enabled', e.target.checked)}
                />
                Ativo
            </label>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {modelOptions ? (
                <select
                    value={data.model || ''}
                    onChange={(e) => onChange(providerKey, 'model', e.target.value)}
                    className="px-3 py-2 border border-gray-300 rounded-lg"
                >
                    {modelOptions.map((m) => (
                        <option key={m} value={m}>{m}</option>
                    ))}
                </select>
            ) : (
                <input
                    type="text"
                    value={data.model || ''}
                    onChange={(e) => onChange(providerKey, 'model', e.target.value)}
                    placeholder="Modelo"
                    className="px-3 py-2 border border-gray-300 rounded-lg"
                />
            )}

            {hideApiKey ? (
                <div className="px-3 py-2 border border-gray-200 rounded-lg text-sm text-gray-500 bg-gray-100">
                    Usa login local do Codex CLI (sem API key no frontend)
                </div>
            ) : (
                <input
                    type="password"
                    value={data.apiKey || ''}
                    onChange={(e) => onChange(providerKey, 'apiKey', e.target.value)}
                    placeholder="API Key"
                    className="px-3 py-2 border border-gray-300 rounded-lg"
                />
            )}
        </div>
    </div>
);

export default Config;
