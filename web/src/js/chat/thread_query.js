// FILE: .\web\src\js\chat\thread_query.js
// PURPOSE: Chat: Thread Query.

import { showToast } from '../utils/toast.js';
import { els } from './elements.js';
import { chatState } from './state.js';
import { renderMessages } from './thread_render.js';

const MESSAGE_PAGE_SIZE = 10;

// loadMessages loads messages for the active thread with pagination.
export async function loadMessages(scrollToBottom = false) {
    if (!chatState.activeUserId || chatState.loadingMessages) return;
    chatState.loadingMessages = true;
    try {
        const isPaginating = chatState.messages.length > 0;
        if (!chatState.activeChatId) {
            const summary = chatState.chatSummaries.find(c => c.participant_id === chatState.activeUserId);
            if (summary) chatState.activeChatId = summary.id;
        }
        const data = await fetchMessages(isPaginating);
        const dataMessages = Array.isArray(data) ? data : (data.messages || []);
        chatState.nextCursor = data.next_cursor;
        if (dataMessages.length) {
            chatState.messages = isPaginating ? [...dataMessages, ...chatState.messages] : [...dataMessages];
            renderMessages(isPaginating);
        } else if (!isPaginating) {
            chatState.messages = [];
            renderMessages(false);
        }
        if (!isPaginating && chatState.activeChatId) {
            await markChatRead(chatState.activeChatId);
        }
        if (scrollToBottom) scrollMessagesToBottom();
    } catch (err) {
        console.error(err);
        showToast('Failed to load chat', 'error');
    } finally {
        chatState.loadingMessages = false;
    }
}

// markChatRead marks active chat messages as read and updates summaries.
export async function markChatRead(chatId) {
    if (!chatId) return;
    const summary = chatState.chatSummaries.find(c => c.id === chatId);
    if (summary && Number(summary.unread_count || 0) === 0) return;
    try {
        const res = await fetch(`/api/chats/${chatId}/read`, { method: 'POST' });
        if (!res.ok) return;
        const updated = await res.json();
        const idx = chatState.chatSummaries.findIndex(c => c.id === updated.id || c.participant_id === updated.participant_id);
        if (idx >= 0) {
            chatState.chatSummaries[idx] = { ...chatState.chatSummaries[idx], ...updated };
        } else {
            chatState.chatSummaries.unshift(updated);
        }
        const item = document.querySelector(`.chat-item[data-user-id="${updated.participant_id}"]`);
        if (item) {
            const badge = item.querySelector('.chat-unread');
            if (updated.unread_count > 0) {
                const label = updated.unread_count > 99 ? '99+' : String(updated.unread_count);
                if (badge) {
                    badge.textContent = label;
                } else {
                    const title = item.querySelector('.chat-item-title');
                    if (title) {
                        let meta = title.querySelector('.chat-meta-right');
                        if (!meta) {
                            meta = document.createElement('div');
                            meta.className = 'chat-meta-right';
                            title.appendChild(meta);
                        }
                        const el = document.createElement('span');
                        el.className = 'chat-unread';
                        el.textContent = label;
                        meta.appendChild(el);
                    }
                }
            } else if (badge) {
                badge.remove();
            }
        }
    } catch (err) {
        console.error('Failed to mark chat read', err);
    }
}

// loadMessagesForChat sets active chat ID and loads its messages.
export async function loadMessagesForChat(chatId, scrollToBottom = false) {
    if (!chatId || chatState.loadingMessages) return;
    chatState.activeChatId = chatId;
    await loadMessages(scrollToBottom);
}

// fetchMessages requests chat messages from the API with cursor support.
async function fetchMessages(isPaginating) {
    const params = new URLSearchParams({ limit: String(MESSAGE_PAGE_SIZE) });
    if (chatState.activeChatId) params.append('chat_id', chatState.activeChatId);
    params.append('with', chatState.activeUserId);
    if (chatState.nextCursor) params.append('cursor', chatState.nextCursor);
    const res = await fetch(`/api/chat/messages?${params.toString()}`);
    if (!res.ok) throw new Error('Failed to load messages');
    let data = await res.json();
    if ((!data.messages || data.messages.length === 0) && !isPaginating && chatState.activeChatId) {
        params.delete('chat_id');
        const res2 = await fetch(`/api/chat/messages?${params.toString()}`);
        if (!res2.ok) throw new Error('Failed to load messages');
        data = await res2.json();
    }
    return data;
}

// scrollMessagesToBottom scrolls the chat message container to the bottom.
function scrollMessagesToBottom() {
    const container = els.chatMessages();
    if (container) container.scrollTop = container.scrollHeight;
}

