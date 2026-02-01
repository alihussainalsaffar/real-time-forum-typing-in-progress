// FILE: .\web\src\js\chat\send_http.js
// PURPOSE: Chat: Send Http.

import { showToast } from '../utils/toast.js';
import { chatState } from './state.js';
import { renderChatList } from './list_render.js';
import { renderMessages } from './thread_render.js';
import { upsertMessage } from './thread_state.js';

// sendMessageHttp posts chat message to /api/chat/send and updates UI.
export async function sendMessageHttp(text, clientId) {
    try {
        const res = await fetch('/api/chat/send', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ to: chatState.activeUserId, body: text, client_id: clientId })
        });
        if (!res.ok) throw new Error(await res.text() || 'Failed to send');
        const msg = await res.json();
        const idx = chatState.messages.findIndex(m => m.client_id === clientId);
        if (idx >= 0) {
            chatState.messages[idx] = { ...msg, pending: false };
        } else {
            upsertMessage({ ...msg, pending: false });
        }
        renderMessages();
        updateSummaryAfterSend(msg);
    } catch (err) {
        console.error('HTTP send failed', err);
        showToast('Message failed to send', 'error');
    }
}

// updateSummaryAfterSend updates chat summary metadata after sending.
function updateSummaryAfterSend(msg) {
    const summaryIdx = chatState.chatSummaries.findIndex(c => c.participant_id === chatState.activeUserId || c.id === msg.chat_id);
    if (summaryIdx >= 0) {
        chatState.chatSummaries[summaryIdx] = {
            ...chatState.chatSummaries[summaryIdx],
            last_message: msg.content,
            last_message_at: msg.created_at,
            last_message_sender_id: msg.sender_id
        };
    }
    renderChatList();
}

