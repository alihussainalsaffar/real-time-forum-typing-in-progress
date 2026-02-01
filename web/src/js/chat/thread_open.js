// FILE: .\web\src\js\chat\thread_open.js
// PURPOSE: Chat: Thread Open.

import { els } from './elements.js';
import { chatState } from './state.js';
import { loadMessages, loadMessagesForChat } from './thread_query.js';
import { resetTypingState } from './typing.js';

// openThread opens a chat thread and loads its messages.
export function openThread(userId, nickname, chatId = null) {
    resetTypingState();
    chatState.activeUserId = userId;
    if (!chatId && userId) {
        const summary = chatState.chatSummaries.find(c => c.participant_id === userId);
        chatId = summary ? summary.id : null;
    }
    chatState.activeChatId = chatId;
    chatState.activeNickname = nickname || '';
    chatState.messages = [];
    chatState.nextCursor = null;
    chatState.pendingByClientId = {};
    const thread = els.threadView();
    const list = els.listView();
    if (thread && list) {
        thread.classList.toggle('hidden', !userId);
        list.classList.toggle('hidden', !!userId);
    }
    document.querySelectorAll('.chat-item').forEach((item) => {
        item.classList.toggle('active', item.dataset.userId === String(userId));
    });
    const nameEl = els.chatActiveName();
    if (nameEl) nameEl.textContent = nickname || 'Chat';
    const msgContainer = els.chatMessages();
    if (msgContainer) msgContainer.innerHTML = '';
    if (userId) {
        const summaryIdx = chatState.chatSummaries.findIndex(c => c.participant_id === userId || c.id === chatId);
        if (summaryIdx >= 0) {
            chatState.chatSummaries[summaryIdx] = { ...chatState.chatSummaries[summaryIdx], unread_count: 0 };
        }
        const item = document.querySelector(`.chat-item[data-user-id="${userId}"]`);
        if (item) {
            item.querySelector('.chat-unread')?.remove();
        }
    }
    if (chatState.activeChatId) {
        loadMessagesForChat(chatState.activeChatId, true);
    } else if (userId) {
        loadMessages(true);
    }
}

