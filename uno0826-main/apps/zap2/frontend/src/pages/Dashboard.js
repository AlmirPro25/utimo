import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../lib/api';

const Dashboard = () => {
    const [overview, setOverview] = useState({});
    const [contacts, setContacts] = useState([]);
    const [metrics, setMetrics] = useState({});
    const [session, setSession] = useState({ status: 'initializing', qrCodeDataUrl: '' });
    const [isLoading, setIsLoading] = useState(true);

    useEffect(() => {
        const fetchDashboardData = async () => {
            setIsLoading(true);
            try {
                const [overviewRes, metricsRes, contactsRes] = await Promise.all([
                    api.get('/api/v1/analytics/funnel-overview'),
                    api.get('/api/v1/analytics/performance'),
                    api.get('/api/v1/contacts?limit=10')
                ]);

                setOverview(overviewRes.data);
                setMetrics(metricsRes.data);
                setContacts(contactsRes.data.contacts || []);
            } catch (error) {
                console.error('Falha ao buscar dados do dashboard:', error);
            } finally {
                setIsLoading(false);
            }
        };

        const fetchSession = async () => {
            try {
                const qrRes = await api.get('/api/v1/system/adapter/session');
                setSession(qrRes.data || { status: 'offline', qrCodeDataUrl: '' });
            } catch (_error) {
                setSession({ status: 'offline', qrCodeDataUrl: '' });
            }
        };

        fetchDashboardData();
        fetchSession();

        const interval = setInterval(() => {
            fetchDashboardData();
            fetchSession();
        }, 10000);

        return () => clearInterval(interval);
    }, []);

    const stageColors = {
        lead_quente: 'bg-green-500',
        lead_morno: 'bg-yellow-500',
        lead_frio: 'bg-blue-500',
        cliente: 'bg-purple-500',
        desconhecido: 'bg-gray-400',
    };

    const sessionLabel = {
        connected: 'Conectado',
        qr_pending: 'Aguardando escaneamento',
        disconnected: 'Desconectado',
        auth_failure: 'Falha de autenticacao',
        initializing: 'Inicializando',
        offline: 'Adapter offline'
    };

    return (
        <div className="p-4 md:p-8">
            <h1 className="text-3xl font-bold mb-6 text-gray-800">Dashboard de Performance</h1>

            {isLoading ? (
                <div className="flex justify-center items-center h-64">
                    <div className="loader ease-linear rounded-full border-4 border-t-4 border-gray-200 h-12 w-12 mb-4"></div>
                </div>
            ) : (
                <>
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-6 mb-8">
                        <KPIcard title="Leads Totais" value={metrics.totalLeads || 0} trend={(metrics.totalLeads || 0) - 1000} />
                        <KPIcard title="Vendas Hoje" value={metrics.salesToday || 0} trend={(metrics.salesToday || 0) - 8} />
                        <KPIcard title="Receita Hoje" value={`R$ ${(metrics.revenueToday || 0).toFixed(2)}`} trend={Math.round((metrics.revenueToday || 0) - 500)} />
                        <KPIcard title="Conversao Geral" value={`${metrics.conversionRate || 0}%`} trend={(metrics.conversionRate || 0) - 6} />
                        <KPIcard title="Engajamento" value={`${metrics.engagementRate || 0}%`} trend={(metrics.engagementRate || 0) - 5} />
                    </div>

                    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
                        <div className="lg:col-span-2 bg-white p-6 rounded-lg shadow-md">
                            <h2 className="text-xl font-semibold mb-4 text-gray-700">Visao Geral do Funil</h2>
                            <div className="h-64 flex flex-col justify-end">
                                <FunnelChart data={overview.stages} stageColors={stageColors} />
                            </div>
                        </div>

                        <div className="bg-white p-6 rounded-lg shadow-md">
                            <h2 className="text-xl font-semibold mb-4 text-gray-700">Ultimos Leads Ativos</h2>
                            <ul className="space-y-4">
                                {contacts.map((contact, index) => (
                                    <li key={index} className="flex items-center space-x-3">
                                        <div className={`w-3 h-3 rounded-full ${stageColors[contact.stage] || 'bg-gray-400'}`}></div>
                                        <div>
                                            <p className="font-medium text-gray-800">{contact.name}</p>
                                            <p className="text-sm text-gray-500">{contact.stage}</p>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                            <Link to="/contacts" className="text-blue-500 text-sm mt-4 inline-block hover:underline">Ver todos os leads</Link>
                        </div>
                    </div>

                    <div className="bg-white p-6 rounded-lg shadow-md max-w-xl">
                        <h2 className="text-xl font-semibold mb-3 text-gray-700">Conexao WhatsApp</h2>
                        <p className="text-sm text-gray-600 mb-4">Status: <strong>{sessionLabel[session.status] || session.status}</strong></p>
                        {session.status === 'qr_pending' && session.qrCodeDataUrl ? (
                            <div>
                                <img src={session.qrCodeDataUrl} alt="QR Code WhatsApp" className="w-56 h-56 border rounded-md" />
                                <p className="text-sm text-gray-500 mt-2">Escaneie este QR Code com o WhatsApp para conectar.</p>
                            </div>
                        ) : (
                            <p className="text-sm text-gray-500">Quando o WhatsApp pedir autenticacao, o QR aparece aqui automaticamente.</p>
                        )}
                    </div>
                </>
            )}
        </div>
    );
};

const KPIcard = ({ title, value, trend }) => (
    <div className="bg-white p-6 rounded-lg shadow-md">
        <p className="text-sm font-medium text-gray-500">{title}</p>
        <p className="text-3xl font-bold text-gray-900 mt-1">{value}</p>
        <div className="flex items-center text-sm mt-2">
            <span className={`font-medium ${trend > 0 ? 'text-green-500' : 'text-red-500'}`}>
                {trend > 0 ? `+${trend}` : trend}
            </span>
            <span className="ml-1 text-gray-500">vs Mes Passado</span>
        </div>
    </div>
);

const FunnelChart = ({ data, stageColors }) => {
    if (!data || Object.keys(data).length === 0) return <p className="text-sm text-gray-500">Sem dados do funil.</p>;

    const stages = Object.entries(data).sort((a, b) => b[1] - a[1]);
    const maxCount = Math.max(...stages.map(([, count]) => count), 1);

    return (
        <div className="space-y-2">
            {stages.map(([stage, count]) => (
                <div key={stage} className="flex items-center space-x-3">
                    <span className="text-sm text-gray-600 w-24 capitalize">{stage.replace('_', ' ')}:</span>
                    <div className="flex-1 bg-gray-200 rounded-full h-4 relative">
                        <div className={`h-full rounded-full ${stageColors[stage] || 'bg-gray-400'}`} style={{ width: `${(count / maxCount) * 100}%` }}></div>
                        <span className="absolute right-2 top-0 text-xs text-white font-bold">{count}</span>
                    </div>
                </div>
            ))}
        </div>
    );
};

export default Dashboard;
