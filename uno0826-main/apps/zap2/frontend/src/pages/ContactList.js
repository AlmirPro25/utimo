import React, { useState, useEffect } from 'react';
import { api } from '../lib/api';

const ContactList = () => {
    const [contacts, setContacts] = useState([]);
    const [isLoading, setIsLoading] = useState(true);
    const [error, setError] = useState('');
    const [success, setSuccess] = useState('');
    const [closingContact, setClosingContact] = useState(null);
    const [saleRevenue, setSaleRevenue] = useState('');
    const [isSubmittingSale, setIsSubmittingSale] = useState(false);

    const fetchContacts = async () => {
        setIsLoading(true);
        try {
            const response = await api.get('/api/v1/contacts?limit=50');
            setContacts(response.data.contacts || []);
            setError('');
        } catch (err) {
            setError('Falha ao carregar lista de contatos.');
            console.error(err);
        } finally {
            setIsLoading(false);
        }
    };

    useEffect(() => {
        fetchContacts();
    }, []);

    const stageColors = {
        lead_quente: 'bg-green-100 text-green-800',
        lead_morno: 'bg-yellow-100 text-yellow-800',
        lead_frio: 'bg-blue-100 text-blue-800',
        cliente: 'bg-purple-100 text-purple-800',
        desconhecido: 'bg-gray-100 text-gray-800',
    };

    const openCloseSale = (contact) => {
        setClosingContact(contact);
        setSaleRevenue('');
        setSuccess('');
        setError('');
    };

    const cancelCloseSale = () => {
        if (isSubmittingSale) return;
        setClosingContact(null);
        setSaleRevenue('');
    };

    const submitCloseSale = async () => {
        if (!closingContact) return;

        const normalized = String(saleRevenue).replace(',', '.').trim();
        const revenue = Number(normalized);
        if (!Number.isFinite(revenue) || revenue <= 0) {
            setError('Informe um valor de venda valido (maior que zero).');
            return;
        }

        setIsSubmittingSale(true);
        setError('');
        setSuccess('');
        try {
            await api.patch(`/api/v1/contacts/${closingContact.id}`, {
                stage: 'cliente',
                saleRevenue: revenue,
            });

            setSuccess(`Venda fechada para ${closingContact.name || closingContact.number} com R$ ${revenue.toFixed(2)}.`);
            setClosingContact(null);
            setSaleRevenue('');
            await fetchContacts();
        } catch (err) {
            setError('Falha ao fechar venda.');
            console.error(err);
        } finally {
            setIsSubmittingSale(false);
        }
    };

    return (
        <div className="p-4 md:p-8">
            <h1 className="text-3xl font-bold mb-6 text-gray-800">Lista de Contatos</h1>
            {error && <div className="p-4 mb-4 text-sm text-red-700 bg-red-100 rounded-lg">{error}</div>}
            {success && <div className="p-4 mb-4 text-sm text-green-700 bg-green-100 rounded-lg">{success}</div>}

            {isLoading ? (
                <div className="flex justify-center items-center h-64">
                    <div className="loader ease-linear rounded-full border-4 border-t-4 border-gray-200 h-12 w-12 mb-4"></div>
                </div>
            ) : (
                <div className="bg-white rounded-lg shadow-md overflow-hidden">
                    <table className="min-w-full divide-y divide-gray-200">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Nome</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Numero</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Estagio</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Pontuacao</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Ultima Interacao</th>
                                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Acoes</th>
                            </tr>
                        </thead>
                        <tbody className="bg-white divide-y divide-gray-200">
                            {contacts.map((contact, index) => (
                                <tr key={index}>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">{contact.name}</td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{contact.number}</td>
                                    <td className="px-6 py-4 whitespace-nowrap">
                                        <span className={`px-2 inline-flex text-xs leading-5 font-semibold rounded-full capitalize ${stageColors[contact.stage] || 'bg-gray-100 text-gray-800'}`}>
                                            {contact.stage.replace('_', ' ')}
                                        </span>
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{contact.leadScore}</td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                                        {contact.lastInteraction ? new Date(contact.lastInteraction).toLocaleString('pt-BR') : 'N/A'}
                                    </td>
                                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                                        {contact.stage === 'cliente' ? (
                                            <span className="text-xs font-semibold text-purple-700">Cliente</span>
                                        ) : (
                                            <button
                                                onClick={() => openCloseSale(contact)}
                                                className="px-3 py-1 text-xs font-semibold rounded bg-green-600 text-white hover:bg-green-700"
                                            >
                                                Fechar venda
                                            </button>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            {closingContact && (
                <div className="fixed inset-0 bg-black bg-opacity-40 flex items-center justify-center p-4">
                    <div className="w-full max-w-md bg-white rounded-lg shadow-lg p-6">
                        <h2 className="text-xl font-semibold text-gray-800 mb-2">Fechar venda</h2>
                        <p className="text-sm text-gray-600 mb-4">
                            Contato: <strong>{closingContact.name || closingContact.number}</strong>
                        </p>
                        <label className="block text-sm font-medium text-gray-700 mb-2">Valor da venda (R$)</label>
                        <input
                            type="text"
                            value={saleRevenue}
                            onChange={(e) => setSaleRevenue(e.target.value)}
                            placeholder="Ex: 349.90"
                            className="w-full px-3 py-2 border border-gray-300 rounded-lg mb-4"
                            disabled={isSubmittingSale}
                        />
                        <div className="flex gap-2 justify-end">
                            <button
                                onClick={cancelCloseSale}
                                className="px-4 py-2 rounded border border-gray-300 text-gray-700"
                                disabled={isSubmittingSale}
                            >
                                Cancelar
                            </button>
                            <button
                                onClick={submitCloseSale}
                                className="px-4 py-2 rounded bg-green-600 text-white hover:bg-green-700 disabled:opacity-60"
                                disabled={isSubmittingSale}
                            >
                                {isSubmittingSale ? 'Salvando...' : 'Confirmar venda'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
};

export default ContactList;
