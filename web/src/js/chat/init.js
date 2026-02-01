// FILE: .\web\src\js\chat\init.js
// PURPOSE: Chat: Init.

import { Store } from '../store/index.js';
import { showToast } from '../utils/toast.js';
import { wsClient } from '../ws/index.js';
import { chatState } from './state.js';
import { bindUI, resetChatUI } from './ui.js';
import { loadChatList } from './list_api.js';
import { startChatPolling, stopChatPolling } from './polling.js';
import { handleChatSummaryUpdate, handleIncomingMessage } from './incoming.js';
import { handleAck } from './send.js';
import { handlePresenceSnapshot, handlePresenceUpdate } from './presence.js';
import { handleTyping, handleTypingStop } from './typing.js';

// initChat initializes chat UI, loads data, starts polling, and binds WS listeners.
export function initChat() {
    bindUI();
    if (Store.isLoggedIn()) {
        loadChatList();
        startChatPolling();
    }

    Store.subscribe((state) => {
        if (state.user && chatState.chatSummaries.length === 0) {
            loadChatList();
            startChatPolling();
        }
        if (!state.user) {
            resetChatUI();
            stopChatPolling();
        }
    });

    wsClient.on('message', handleIncomingMessage);
    wsClient.on('chat_summary', handleChatSummaryUpdate);
    wsClient.on('ack', handleAck);
    wsClient.on('presence', handlePresenceUpdate);
    wsClient.on('presence_snapshot', handlePresenceSnapshot);
    wsClient.on('typing', handleTyping);
    wsClient.on('typing_stop', handleTypingStop);
    wsClient.on('error', (payload) => {
        console.error("WS error event:", payload);
        showToast(typeof payload === 'string' ? payload : 'Chat connection error', 'error');
    });
}

