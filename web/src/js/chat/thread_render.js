// FILE: .\web\src\js\chat\thread_render.js
// PURPOSE: Chat: Thread Render.

import { Store } from '../store/index.js';
import { els } from './elements.js';
import { chatState } from './state.js';
import { escapeHtml, formatDateTime } from './utils.js';

// renderMessages renders message bubbles and preserves scroll when prepending.
export function renderMessages(prepend = false) {
    const container = els.chatMessages();
    if (!container) return;
    const prevHeight = container.scrollHeight;
    const prevScroll = container.scrollTop;
    container.innerHTML = '';
    chatState.messages.forEach((msg) => {
        const bubble = buildMessageBubble(msg);
        container.appendChild(bubble);
    });
    if (prepend) {
        container.scrollTop = container.scrollHeight - prevHeight + prevScroll;
    }
}

// buildMessageBubble builds a DOM bubble for a chat message.
function buildMessageBubble(msg) {
    const bubble = document.createElement('div');
    const user = Store.getState().user || {};
    const isMine = msg.sender_id === user.id;
    const senderLabel = isMine ? 'You' : (msg.sender_nickname || chatState.activeNickname || 'User');
    const timeStr = formatDateTime(msg.created_at || msg.CreatedAt || msg.createdAt || new Date().toISOString());
    bubble.className = `chat-message ${isMine ? 'mine' : 'theirs'} ${msg.pending ? 'pending' : ''}`;
    bubble.dataset.messageId = msg.id;
    if (msg.client_id) bubble.dataset.clientId = msg.client_id;
    bubble.innerHTML = `
        <div class="chat-bubble">
            <div class="chat-body">${escapeHtml(msg.content)}</div>
            <div class="chat-meta">${senderLabel} - ${timeStr}${msg.pending ? ' - sending...' : ''}</div>
        </div>
    `;
    return bubble;
}

