import React from 'react';
import { Link } from 'react-router-dom';
import { clearDashboardAuth } from '../lib/api';

const Header = () => {
    const handleLogout = () => {
        clearDashboardAuth();
        window.location.reload();
    };

    return (
        <header className="bg-white shadow-md">
            <div className="container mx-auto px-4 py-4 flex justify-between items-center">
                <Link to="/" className="text-2xl font-bold text-gray-800 flex items-center">
                    <span role="img" aria-label="rocket" className="mr-2 text-2xl">AI</span>
                    MANIFEST-ARCHITECT
                </Link>
                <nav className="space-x-4">
                    <Link to="/dashboard" className="text-gray-600 hover:text-blue-600 font-medium">Dashboard</Link>
                    <Link to="/contacts" className="text-gray-600 hover:text-blue-600 font-medium">Contatos</Link>
                    <Link to="/config" className="text-gray-600 hover:text-blue-600 font-medium">Configuracoes IA</Link>
                    <Link to="/operations" className="text-gray-600 hover:text-blue-600 font-medium">Operacoes</Link>
                    <button onClick={handleLogout} className="text-gray-600 hover:text-red-600 font-medium">Sair</button>
                </nav>
            </div>
        </header>
    );
};

export default Header;
