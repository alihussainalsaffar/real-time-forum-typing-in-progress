// FILE: .\web\src\js\chat\incoming.js
// PURPOSE: Chat: Incoming.

import { Store } from '../store/index.js';
import { showToast } from '../utils/toast.js';
import { chatState } from './state.js';
import { applyPresenceToSummaries, renderChatList } from './list_render.js';
import { els } from './elements.js';
import { renderMessages } from './thread_render.js';
import { upsertMessage } from './thread_state.js';
import { pushNotification } from '../notifications/index.js';
import { markChatRead } from './thread_query.js';
import { clearTypingIndicator } from './typing.js';

// handleIncomingMessage merges inbound WS message into state and updates UI.
export function handleIncomingMessage(payload) {
    if (!payload || !payload.message) return;
    const msg = payload.message;
    const user = Store.getState().user || {};
    const otherId = msg.sender_id === user.id ? msg.recipient_id : msg.sender_id;
    const isFromSelf = msg.sender_id === user.id;
    const threadView = els.threadView();
    const isThreadOpen = !!threadView && !threadView.classList.contains('hidden');
    const isActiveChat = chatState.activeUserId && otherId === chatState.activeUserId;
    const isReadingThread = isThreadOpen && isActiveChat;

    const pendingIdx = chatState.messages.findIndex(m => m.pending && m.content === msg.content && m.sender_id === msg.sender_id);
    if (pendingIdx >= 0) {
        chatState.messages[pendingIdx] = { ...msg, pending: false };
    } else if (chatState.activeUserId && otherId === chatState.activeUserId) {
        upsertMessage(msg);
    }

    if (payload.chat) {
        if (isActiveChat && payload.chat.id && !chatState.activeChatId) {
            chatState.activeChatId = payload.chat.id;
        }
        if (isReadingThread) {
            payload.chat.unread_count = 0;
        }
        handleChatSummaryUpdate(payload.chat);
    } else if (otherId) {
        const idx = chatState.chatSummaries.findIndex(c => c.participant_id === otherId);
        if (idx >= 0) {
            const currentUnread = Number(chatState.chatSummaries[idx].unread_count || 0);
            const shouldIncrement = !isFromSelf && !isActiveChat;
            chatState.chatSummaries[idx] = {
                ...chatState.chatSummaries[idx],
                last_message: msg.content,
                last_message_at: msg.created_at,
                last_message_sender_id: msg.sender_id,
                unread_count: shouldIncrement ? currentUnread + 1 : currentUnread
            };
            applyPresenceToSummaries();
            renderChatList();
        }
    }

    if (isReadingThread) {
        renderMessages();
        scrollMessagesToBottom();
        clearTypingIndicator();
        const chatId = payload.chat?.id || chatState.activeChatId;
        if (chatId) markChatRead(chatId);
    } else if (otherId && !isThreadOpen) {
        showToast(`New message from ${payload.chat ? payload.chat.participant_nickname : 'chat'}`);
    }

    if (!isFromSelf && !isThreadOpen) {
        const senderName = payload.chat ? payload.chat.participant_nickname : (msg.sender_nickname || 'New message');
        pushNotification('New message', `${senderName}: ${msg.content}`);
    }
}

// handleChatSummaryUpdate upserts a summary and re-renders the chat list.
export function handleChatSummaryUpdate(summary) {
    if (!summary || !summary.participant_id) return;
    const idx = chatState.chatSummaries.findIndex(c => c.participant_id === summary.participant_id || c.id === summary.id);
    if (idx >= 0) {
        chatState.chatSummaries[idx] = { ...chatState.chatSummaries[idx], ...summary };
    } else {
        chatState.chatSummaries.unshift(summary);
    }
    applyPresenceToSummaries();
    renderChatList();
}

// scrollMessagesToBottom scrolls the chat message container to the bottom.
function scrollMessagesToBottom() {
    const container = document.getElementById('chat-messages');
    if (container) container.scrollTop = container.scrollHeight;
}

