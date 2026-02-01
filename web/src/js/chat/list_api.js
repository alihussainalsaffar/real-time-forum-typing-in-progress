// FILE: .\web\src\js\chat\list_api.js
// PURPOSE: Chat: List Api.

import { showToast } from '../utils/toast.js';
import { els } from './elements.js';
import { chatState } from './state.js';
import { applyPresenceToSummaries, renderChatList } from './list_render.js';
import { openThread } from './thread_open.js';

// startChatByNickname creates or opens a chat for the given nickname.
export async function startChatByNickname() {
    const nickname = (els.startInput().value || '').trim();
    if (!nickname) return;
    try {
        const res = await fetch('/api/chats', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ nickname })
        });
        if (!res.ok) {
            const txt = await res.text();
            showToast(txt || 'Could not start chat', 'error');
            return;
        }
        await loadChatList();
        const summary = chatState.chatSummaries.find(c => c.participant_nickname === nickname);
        if (summary) {
            openThread(summary.participant_id, summary.participant_nickname, summary.id);
        }
    } catch (err) {
        console.error(err);
        showToast('Failed to start chat', 'error');
    }
}

// loadChatList fetches chat summaries and renders the list.
export async function loadChatList() {
    try {
        const res = await fetch('/api/chat/users');
        if (!res.ok) throw new Error('Failed to load chats');
        chatState.chatSummaries = await res.json();
        applyPresenceToSummaries();
        renderChatList();
    } catch (err) {
        console.error(err);
    }
}

