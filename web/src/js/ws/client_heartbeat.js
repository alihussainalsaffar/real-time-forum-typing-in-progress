// FILE: .\web\src\js\ws\client_heartbeat.js
// PURPOSE: WebSocket: Client Heartbeat.

// attachHeartbeatMethods adds heartbeat timers and pong handling to the WS client.
export function attachHeartbeatMethods(WebSocketClient) {
    WebSocketClient.prototype.startHeartbeat = function startHeartbeat() {
        this.stopHeartbeat();
        this.heartbeatTimer = setInterval(() => {
            this.send("heartbeat", {});
        }, 25000);
    };

    WebSocketClient.prototype.stopHeartbeat = function stopHeartbeat() {
        if (this.heartbeatTimer) {
            clearInterval(this.heartbeatTimer);
            this.heartbeatTimer = null;
        }
    };
}

