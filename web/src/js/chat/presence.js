// FILE: .\web\src\js\chat\presence.js
// PURPOSE: Chat: Presence.

import { chatState } from './state.js';
import { applyPresenceToSummaries, renderChatList } from './list_render.js';

// handlePresenceUpdate updates a single user presence state.
export function handlePresenceUpdate(payload) {
    if (!payload || !payload.user_id) return;
    chatState.presenceState[payload.user_id] = {
        online: payload.online,
        last_seen: payload.last_seen
    };
    applyPresenceToSummaries();
    renderChatList();
}

// handlePresenceSnapshot replaces presence state with full snapshot.
export function handlePresenceSnapshot(payload) {
    if (!payload) return;
    chatState.presenceState = payload;
    applyPresenceToSummaries();
    renderChatList();
}

