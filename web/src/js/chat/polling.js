// FILE: .\web\src\js\chat\polling.js
// PURPOSE: Chat: Polling.

import { Store } from '../store/index.js';
import { chatState } from './state.js';
import { loadChatList } from './list_api.js';

// startChatPolling starts periodic chat summary refresh.
export function startChatPolling() {
    if (chatState.pollTimer) return;
    chatState.pollTimer = setInterval(() => {
        if (Store.isLoggedIn()) {
            loadChatList();
        }
    }, 10000);
}

// stopChatPolling stops periodic chat summary refresh.
export function stopChatPolling() {
    if (chatState.pollTimer) {
        clearInterval(chatState.pollTimer);
        chatState.pollTimer = null;
    }
}

