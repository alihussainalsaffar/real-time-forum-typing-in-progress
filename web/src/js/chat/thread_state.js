import { els } from './elements.js';
import { chatState } from './state.js';
import { loadMessages } from './thread_query.js';

// upsertMessage adds or updates a message in thread state.
export function upsertMessage(msg) {
    if (!msg) return;
    if (!msg.id) {
        chatState.messages = [...chatState.messages, msg];
        return;
    }
    const idx = chatState.messages.findIndex(m => m.id === msg.id);
    if (idx >= 0) {
        chatState.messages[idx] = { ...chatState.messages[idx], ...msg };
    } else {
        chatState.messages = [...chatState.messages, msg];
    }
}

// handleScrollLoad loads older messages when scrolled near top.
export async function handleScrollLoad() {
    const container = els.chatMessages();
    if (!container) return;

    // Release the lock once the user scrolls away from the top.
    if (container.scrollTop > 80) {
        chatState.paginationLock = false;
    }

    if (!chatState.nextCursor || chatState.loadingMessages || chatState.paginationLock) return;
    if (container.scrollTop < 40) {
        chatState.paginationLock = true;
        await loadMessages(false);
    }
}
