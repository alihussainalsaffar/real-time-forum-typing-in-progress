// FILE: .\web\src\js\chat\send_core.js
// PURPOSE: Chat: Send Core.

import { Store } from '../store/index.js';
import { els } from './elements.js';
import { chatState } from './state.js';
import { renderMessages } from './thread_render.js';
import { upsertMessage } from './thread_state.js';
import { sendMessageHttp } from './send_http.js';
import { stopTypingOutbound } from './typing.js';

// sendMessage builds an optimistic message and sends it via HTTP.
export function sendMessage() {
    if (!chatState.activeUserId) return;
    const input = els.chatInput();
    if (!input) return;
    const text = (input.value || '').trim();
    if (!text) return;

    stopTypingOutbound();

    const clientId = crypto.randomUUID ? crypto.randomUUID() : String(Date.now());
    const user = Store.getState().user || {};
    const temp = {
        id: `temp-${clientId}`,
        sender_id: user.id,
        sender_nickname: user.nickname,
        recipient_id: chatState.activeUserId,
        content: text,
        created_at: new Date().toISOString(),
        pending: true,
        client_id: clientId
    };
    upsertMessage(temp);
    renderMessages();
    input.value = '';
    scrollMessagesToBottom();
    chatState.pendingByClientId[clientId] = temp;
    sendMessageHttp(text, clientId);
}

// handleAck clears pending state when server ack is received.
export function handleAck(payload) {
    if (!payload || !payload.client_id) return;
    const msgIdx = chatState.messages.findIndex((m) => m.client_id === payload.client_id);
    if (msgIdx >= 0) {
        chatState.messages[msgIdx].pending = false;
        chatState.messages[msgIdx].id = payload.message_id || chatState.messages[msgIdx].id;
        renderMessages();
    }
    const bubble = document.querySelector(`[data-client-id="${payload.client_id}"]`);
    if (bubble) {
        bubble.classList.remove('pending');
        bubble.dataset.messageId = payload.message_id;
    }
    delete chatState.pendingByClientId[payload.client_id];
}

// scrollMessagesToBottom scrolls the chat message container to the bottom.
function scrollMessagesToBottom() {
    const container = els.chatMessages();
    if (container) container.scrollTop = container.scrollHeight;
}

