
-- Estrutura de banco de dados para a reconstrução
-- Cria as tabelas necessárias para os modelos Go

-- Tabela de Contatos (Leads)
CREATE TABLE IF NOT EXISTS contacts (
    id VARCHAR(255) PRIMARY KEY,
    number VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255),
    stage VARCHAR(255) NOT NULL DEFAULT 'desconhecido',
    lead_score INT NOT NULL DEFAULT 0,
    purchase_intent INT NOT NULL DEFAULT 0,
    last_interaction TIMESTAMP WITH TIME ZONE,
    profile TEXT,
    forbidden_topics TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Tabela de Histórico de Conversas (mensagens)
CREATE TABLE IF NOT EXISTS conversation_messages (
    id SERIAL PRIMARY KEY,
    contact_id VARCHAR(255) NOT NULL,
    role VARCHAR(255) NOT NULL,
    body TEXT,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_contact FOREIGN KEY(contact_id) REFERENCES contacts(id) ON DELETE CASCADE
);

-- Tabela de Galeria de Mídias
CREATE TABLE IF NOT EXISTS media (
    id UUID PRIMARY KEY,
    filename VARCHAR(255) UNIQUE NOT NULL,
    filepath VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL,
    description TEXT,
    tags TEXT,
    price DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    view_once BOOLEAN NOT NULL DEFAULT FALSE,
    ai_analyzed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Tabela de Eventos do Funil (para o `salesAutopilot` e `verifier`)
CREATE TABLE IF NOT EXISTS funnel_events (
    id SERIAL PRIMARY KEY,
    contact_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    stage VARCHAR(255),
    action_type VARCHAR(255),
    probability DECIMAL(5, 2) NOT NULL DEFAULT 0.00,
    churn_risk DECIMAL(5, 2) NOT NULL DEFAULT 0.00,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_funnel_contact FOREIGN KEY(contact_id) REFERENCES contacts(id) ON DELETE CASCADE
);

-- Configuracao global do agente (persistida como JSON)
CREATE TABLE IF NOT EXISTS system_configs (
    config_key VARCHAR(128) PRIMARY KEY,
    config_json TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
