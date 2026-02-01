// FILE: .\web\src\js\chat\state.js
// PURPOSE: Chat: State.

export const chatState = {
    chatSummaries: [],
    presenceState: {},
    activeUserId: null,
    activeChatId: null,
    activeNickname: '',
    messages: [],
    nextCursor: null,
    loadingMessages: false,
    paginationLock: false,
    pendingByClientId: {},
    pollTimer: null
};

// resetChatState resets in-memory chat state to defaults.
export function resetChatState() {
    chatState.chatSummaries = [];
    chatState.presenceState = {};
    chatState.activeUserId = null;
    chatState.activeChatId = null;
    chatState.activeNickname = '';
    chatState.messages = [];
    chatState.nextCursor = null;
    chatState.pendingByClientId = {};
    chatState.paginationLock = false;
}

