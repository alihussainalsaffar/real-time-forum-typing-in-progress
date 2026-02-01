/**
 * FILE: web/js/ws/index.js
 * PURPOSE: WebSocket client exports and singleton.
 */

import { WebSocketClient } from './client.js';

// SINGLETON: We create one single instance of the client and share it across the whole app.
const protocol = location.protocol === 'https:' ? 'wss' : 'ws';
export const wsClient = new WebSocketClient(`${protocol}://${location.host}/api/ws`);
