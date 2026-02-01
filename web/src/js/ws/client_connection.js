// FILE: .\web\src\js\ws\client_connection.js
// PURPOSE: WebSocket: Client Connection.

// attachConnectionMethods adds connect/disconnect helpers to the WS client.
export function attachConnectionMethods(WebSocketClient) {
    WebSocketClient.prototype.connect = function connect() {
        if (this.socket && (this.socket.readyState === WebSocket.OPEN || this.socket.readyState === WebSocket.CONNECTING)) {
            return;
        }
        this.shouldReconnect = true;
        console.log('ws connect attempt', this.url);
        this.socket = new WebSocket(this.url);
        this.socket.onopen = () => this.handleOpen();
        this.socket.onmessage = (event) => this.handleMessageEvent(event);
        this.socket.onclose = () => this.handleClose();
        this.socket.onerror = (error) => this.handleError(error);
    };

    WebSocketClient.prototype.disconnect = function disconnect() {
        this.shouldReconnect = false;
        this.stopHeartbeat();
        if (this.socket) {
            try {
                this.socket.onclose = null;
                this.socket.onerror = null;
                this.socket.close();
            } catch (_) { }
        }
        this.socket = null;
    };

    WebSocketClient.prototype.isOpen = function isOpen() {
        return this.socket && this.socket.readyState === WebSocket.OPEN;
    };
}

