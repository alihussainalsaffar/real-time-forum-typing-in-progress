// FILE: .\web\src\js\ws\client_listeners.js
// PURPOSE: WebSocket: Client Listeners.

// attachListenerMethods adds WS event dispatch and handler registration.
export function attachListenerMethods(WebSocketClient) {
    WebSocketClient.prototype.on = function on(type, callback) {
        if (!this.listeners[type]) {
            this.listeners[type] = [];
        }
        this.listeners[type].push(callback);
    };

    WebSocketClient.prototype.handleOpen = function handleOpen() {
        console.log("WebSocket Connected.");
        this.flushQueue();
        this.startHeartbeat();
        if (this.listeners['open']) {
            this.listeners['open'].forEach(cb => cb());
        }
    };

    WebSocketClient.prototype.handleMessageEvent = function handleMessageEvent(event) {
        try {
            const msg = JSON.parse(event.data);
            this.handleMessage(msg);
        } catch (e) {
            console.error("Failed to parse WS message", e);
        }
    };

    WebSocketClient.prototype.handleMessage = function handleMessage(msg) {
        if (this.listeners[msg.type]) {
            this.listeners[msg.type].forEach(cb => cb(msg.payload));
        }
    };

    WebSocketClient.prototype.handleClose = function handleClose() {
        console.log("WebSocket Closed.");
        this.stopHeartbeat();
        if (this.shouldReconnect) {
            console.log("Reconnecting in 2 seconds...");
            setTimeout(() => this.connect(), this.reconnectInterval);
        }
    };

    WebSocketClient.prototype.handleError = function handleError(error) {
        console.error("WebSocket Error:", error);
    };
}

