// FILE: .\web\src\js\chat\list_render.js
// PURPOSE: Chat: List Render.

import { Store } from '../store/index.js';
import { els } from './elements.js';
import { chatState } from './state.js';
import { formatTime } from './utils.js';
import { openThread } from './thread_open.js';
import { sortByRecentMessage } from './sort.js';

// renderChatList renders chat summaries with unread counts and presence.
export function renderChatList() {
    const listEl = els.list();
    let emptyEl = els.listEmpty();
    if (!listEl) return;
    if (!emptyEl) {
        emptyEl = document.createElement('div');
        emptyEl.id = 'chat-list-empty';
        emptyEl.className = 'chat-empty';
        emptyEl.textContent = 'No chats yet.';
    }
    listEl.innerHTML = '';
    listEl.appendChild(emptyEl);
    if (!chatState.chatSummaries.length) {
        emptyEl.classList.remove('hidden');
        return;
    }
    emptyEl.classList.add('hidden');

    sortByRecentMessage(chatState.chatSummaries);
    chatState.chatSummaries.forEach((chat) => {
        const item = document.createElement('div');
        const isActive = chat.participant_id === chatState.activeUserId || (chatState.activeChatId && chat.id === chatState.activeChatId);
        item.className = `chat-item${isActive ? ' active' : ''}`;
        item.dataset.userId = chat.participant_id;
        const user = Store.getState().user || {};
        let lastSnippet = 'Say hello!';
        if (chat.last_message) {
            const prefix = chat.last_message_sender_id === user.id ? 'You: ' : `${chat.participant_nickname}: `;
            lastSnippet = `${prefix}${chat.last_message.substring(0, 40)}`;
        }
        const presenceDot = chat.online ? 'dot-online' : 'dot-offline';
        const timeLabel = chat.last_message_at ? formatTime(chat.last_message_at) : '';
        const unreadCount = Number(chat.unread_count || 0);
        const unreadLabel = unreadCount > 99 ? '99+' : String(unreadCount);
        const metaRight = (timeLabel || unreadCount > 0)
            ? `<div class="chat-meta-right">
                    ${timeLabel ? `<div class="chat-time">${timeLabel}</div>` : ''}
                    ${unreadCount > 0 ? `<span class="chat-unread" aria-label="${unreadCount} unread messages">${unreadLabel}</span>` : ''}
               </div>`
            : '';
        item.innerHTML = `
            <div class="chat-item-title">
                <div class="chat-name">
                    <span class="presence ${presenceDot}"></span>
                    ${chat.participant_nickname}
                </div>
                ${metaRight}
            </div>
            <div class="chat-item-preview">
                <div class="chat-preview">${lastSnippet}</div>
            </div>
        `;
        item.addEventListener('click', () => openThread(chat.participant_id, chat.participant_nickname, chat.id));
        listEl.appendChild(item);
    });
}

// applyPresenceToSummaries merges presence data into chat summaries before render.
export function applyPresenceToSummaries() {
    if (!Array.isArray(chatState.chatSummaries)) {
        chatState.chatSummaries = [];
    }
    if (!chatState.presenceState) {
        chatState.presenceState = {};
    }
    chatState.chatSummaries = chatState.chatSummaries.map((c) => {
        if (chatState.presenceState[c.participant_id]) {
            return {
                ...c,
                online: chatState.presenceState[c.participant_id].online,
                last_seen: chatState.presenceState[c.participant_id].last_seen
            };
        }
        return c;
    });
}

