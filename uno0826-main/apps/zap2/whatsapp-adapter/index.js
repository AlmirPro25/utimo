require('dotenv').config();

const { Client, LocalAuth, MessageMedia } = require('whatsapp-web.js');
const qrcode = require('qrcode-terminal');
const QRCode = require('qrcode');
const express = require('express');
const http = require('http');
const axios = require('axios');
const fs = require('fs/promises');
const path = require('path');

const GO_BACKEND_URL = process.env.GO_BACKEND_URL || 'http://localhost:8080';
const ADAPTER_TOKEN = process.env.ADAPTER_TOKEN || '';
const PORT = process.env.PORT || 3001;
const ALLOWED_ORIGIN = process.env.FRONTEND_ORIGIN || 'http://localhost:3000';
const SESSION_DIR = path.join(__dirname, '.wwebjs_auth', 'session-whatsapp-client');
const WHATSAPP_HEADLESS = String(process.env.WHATSAPP_HEADLESS || 'false').toLowerCase() === 'true';

let qrCodeDataUrl = '';
let sessionStatus = 'initializing';
let isInitializing = false;
let reinitTimer = null;
let isRestarting = false;
let runtimeHeadless = WHATSAPP_HEADLESS;
let client = null;

process.on('unhandledRejection', (reason) => {
    console.error('Unhandled rejection no adapter:', reason);
});

process.on('uncaughtException', (err) => {
    console.error('Uncaught exception no adapter:', err);
    sessionStatus = 'error';
});

async function cleanupChromiumLocks() {
    const lockFiles = ['SingletonLock', 'SingletonCookie', 'SingletonSocket', 'DevToolsActivePort'];
    for (const file of lockFiles) {
        const full = path.join(SESSION_DIR, file);
        try {
            await fs.rm(full, { force: true });
        } catch (_err) {
            // best effort
        }
    }
}

function scheduleReinitialize(delayMs = 3000) {
    if (reinitTimer) return;
    reinitTimer = setTimeout(async () => {
        reinitTimer = null;
        await cleanupChromiumLocks();
        await bootClient();
    }, delayMs);
}

function createClient() {
    return new Client({
        authStrategy: new LocalAuth({ clientId: 'whatsapp-client' }),
        puppeteer: {
            executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || undefined,
            headless: runtimeHeadless,
            defaultViewport: null,
            args: [
                '--start-maximized',
                '--no-sandbox',
                '--disable-setuid-sandbox',
                '--unhandled-rejections=strict'
            ]
        }
    });
}

function bindClientEvents(c) {
    c.on('qr', async (qr) => {
        sessionStatus = 'qr_pending';
        console.log('QR CODE RECEBIDO. Escaneie para conectar:');
        qrcode.generate(qr, { small: true });

        try {
            qrCodeDataUrl = await QRCode.toDataURL(qr, { margin: 1, scale: 8 });
        } catch (err) {
            console.error('Falha ao gerar QR em data URL:', err.message);
        }
    });

    c.on('ready', () => {
        sessionStatus = 'connected';
        qrCodeDataUrl = '';
        console.log('WhatsApp Client pronto e conectado.');
    });

    c.on('auth_failure', (msg) => {
        sessionStatus = 'auth_failure';
        console.error('Falha de autenticacao WhatsApp:', msg);
        scheduleReinitialize(5000);
    });

    c.on('disconnected', (reason) => {
        sessionStatus = 'disconnected';
        console.error('WhatsApp desconectado:', reason);
        scheduleReinitialize(3000);
    });

    c.on('change_state', (state) => {
        console.log('Estado do cliente WhatsApp:', state);
    });

    c.on('message', async (message) => {
        if (message.fromMe) return;

        const contact = await message.getContact();

        try {
            const payload = {
                from: message.from,
                to: message.to,
                timestamp: message.timestamp,
                body: message.body,
                mediaData: null,
                contactName: contact.name || contact.pushname || message.from.split('@')[0],
            };

            if (message.hasMedia) {
                const media = await message.downloadMedia();
                if (media && media.data) {
                    payload.mediaData = {
                        base64: media.data,
                        mimeType: media.mimetype,
                        filename: media.filename || 'media'
                    };
                }
            }

            const headers = {};
            if (ADAPTER_TOKEN) headers['X-Adapter-Token'] = ADAPTER_TOKEN;

            await axios.post(`${GO_BACKEND_URL}/api/v1/messaging/inbound`, payload, {
                headers,
                timeout: 10000,
            });
        } catch (error) {
            console.error('Erro ao enviar mensagem para o Go Backend:', error.message);
        }
    });
}

const app = express();
app.disable('x-powered-by');
app.use(express.json({ limit: '2mb' }));

app.use((req, res, next) => {
    res.setHeader('Access-Control-Allow-Origin', ALLOWED_ORIGIN);
    res.setHeader('Access-Control-Allow-Methods', 'GET,POST,OPTIONS');
    res.setHeader('Access-Control-Allow-Headers', 'Content-Type, Authorization, X-Adapter-Token');
    if (req.method === 'OPTIONS') return res.status(204).end();
    return next();
});

app.get('/healthz', (_req, res) => {
    res.status(200).json({ status: 'ok' });
});

function requireAdapterToken(req, res, next) {
    if (!ADAPTER_TOKEN) return next();
    const provided = req.header('x-adapter-token');
    if (provided !== ADAPTER_TOKEN) {
        return res.status(401).json({ error: 'token do adapter invalido' });
    }
    return next();
}

app.use('/api/v1', requireAdapterToken);

app.get('/api/v1/session/status', (_req, res) => {
    res.status(200).json({ status: sessionStatus, hasQrCode: Boolean(qrCodeDataUrl), headless: runtimeHeadless });
});

app.get('/api/v1/session/qr', (_req, res) => {
    res.status(200).json({ status: sessionStatus, qrCodeDataUrl, headless: runtimeHeadless });
});

app.post('/api/v1/session/restart', async (_req, res) => {
    try {
        await restartSession();
        return res.status(200).json({
            success: true,
            status: sessionStatus,
            restarted: true,
            message: 'Sessao reiniciada. Aguarde novo QR.'
        });
    } catch (error) {
        return res.status(500).json({
            success: false,
            status: sessionStatus,
            restarted: false,
            message: error.message
        });
    }
});

app.post('/api/v1/session/mode', async (req, res) => {
    const { headless } = req.body || {};
    if (typeof headless !== 'boolean') {
        return res.status(400).json({ success: false, error: 'Parametro "headless" deve ser boolean.' });
    }

    runtimeHeadless = headless;
    try {
        await restartSession();
        return res.status(200).json({
            success: true,
            status: sessionStatus,
            headless: runtimeHeadless,
            message: 'Modo do WhatsApp atualizado com sucesso.'
        });
    } catch (error) {
        return res.status(500).json({ success: false, status: sessionStatus, headless: runtimeHeadless, error: error.message });
    }
});

app.post('/api/v1/messaging/outbound', async (req, res) => {
    const { to, message } = req.body;
    if (!to || !message) {
        return res.status(400).json({ error: 'Parametros "to" e "message" sao obrigatorios.' });
    }

    if (sessionStatus !== 'connected') {
        return res.status(503).json({ success: false, error: 'WhatsApp ainda nao conectado para envio.' });
    }

    try {
        await client.sendMessage(to, message);
        return res.status(200).json({ success: true, message: 'Mensagem enviada.' });
    } catch (error) {
        console.error('Erro ao enviar mensagem via WhatsApp:', error.message);
        return res.status(500).json({ success: false, error: error.message });
    }
});

app.post('/api/v1/messaging/media', async (req, res) => {
    const { to, message, mediaBase64, mediaMimeType, mediaFilename } = req.body;
    if (!to || !message || !mediaBase64 || !mediaMimeType) {
        return res.status(400).json({ error: 'Parametros "to", "message", "mediaBase64" e "mediaMimeType" sao obrigatorios.' });
    }

    if (sessionStatus !== 'connected') {
        return res.status(503).json({ success: false, error: 'WhatsApp ainda nao conectado para envio.' });
    }

    try {
        const media = new MessageMedia(mediaMimeType, mediaBase64, mediaFilename);
        await client.sendMessage(to, media, { caption: message });
        return res.status(200).json({ success: true, message: 'Midia enviada.' });
    } catch (error) {
        console.error('Erro ao enviar midia via WhatsApp:', error.message);
        return res.status(500).json({ success: false, error: error.message });
    }
});

async function bootClient() {
    if (isInitializing) return;
    isInitializing = true;
    try {
        if (!client) {
            client = createClient();
            bindClientEvents(client);
        }
        sessionStatus = 'initializing';
        await client.initialize();
    } catch (err) {
        sessionStatus = 'auth_failure';
        console.error('Falha ao inicializar o cliente WhatsApp:', err);
        scheduleReinitialize(5000);
    } finally {
        isInitializing = false;
    }
}

async function restartSession() {
    if (isRestarting) return;
    isRestarting = true;
    try {
        sessionStatus = 'restarting';
        qrCodeDataUrl = '';
        if (reinitTimer) {
            clearTimeout(reinitTimer);
            reinitTimer = null;
        }
        if (client) {
            await client.destroy().catch(() => {});
        }
        client = null;
        await cleanupChromiumLocks();
        await bootClient();
    } finally {
        isRestarting = false;
    }
}

bootClient();

http.createServer(app).listen(PORT, () => {
    console.log(`Node.js WhatsApp Adapter rodando na porta ${PORT}`);
});

