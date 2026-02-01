// FILE: .\web\src\js\ws\client.js
// PURPOSE: WebSocket: Client.

import { attachConnectionMethods } from './client_connection.js';
import { attachHeartbeatMethods } from './client_heartbeat.js';
import { attachListenerMethods } from './client_listeners.js';
import { attachQueueMethods } from './client_queue.js';

export class WebSocketClient {
    constructor(url, options = {}) {
        this.url = url;
        this.socket = null;
        this.listeners = {};
        this.reconnectInterval = options.reconnectInterval || 2000;
        this.pendingQueue = [];
        this.heartbeatTimer = null;
        this.shouldReconnect = true;
    }
}

attachConnectionMethods(WebSocketClient);
attachHeartbeatMethods(WebSocketClient);
attachListenerMethods(WebSocketClient);
attachQueueMethods(WebSocketClient);

