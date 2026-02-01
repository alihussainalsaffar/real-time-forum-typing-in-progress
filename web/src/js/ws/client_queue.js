// FILE: .\web\src\js\ws\client_queue.js
// PURPOSE: WebSocket: Client Queue.

// attachQueueMethods adds queued send to buffer messages before connection.
export function attachQueueMethods(WebSocketClient) {
    WebSocketClient.prototype.flushQueue = function flushQueue() {
        if (!this.socket || this.socket.readyState !== WebSocket.OPEN) return;
        while (this.pendingQueue.length) {
            this.socket.send(this.pendingQueue.shift());
        }
    };

    WebSocketClient.prototype.send = function send(type, payload = {}) {
        const msg = JSON.stringify({ type, payload });
        if (this.socket && this.socket.readyState === WebSocket.OPEN) {
            this.socket.send(msg);
        } else {
            this.pendingQueue.push(msg);
        }
    };
}

