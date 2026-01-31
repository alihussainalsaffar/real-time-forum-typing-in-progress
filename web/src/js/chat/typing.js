// FILE: .\web\src\js\chat\typing.js
// PURPOSE: Chat: Typing indicator.

import { wsClient } from '../ws/index.js';
import { Store } from '../store/index.js';
import { els } from './elements.js';
import { chatState } from './state.js';
import { throttle } from './utils.js';

const OUTBOUND_THROTTLE_MS = 300;
const OUTBOUND_IDLE_MS = 700;
const INBOUND_HIDE_MS = 2200;

let outboundIdleTimer = null;
let outboundActive = false;
let outboundSuppressed = false;

let inboundTimer = null;
let inboundActive = false;

// FUNCTION: sendTypingStart
// PURPOSE: Sends a typing-start WS event for the active chat peer.
// INPUT: none (reads chatState.activeUserId/chatState.activeChatId).
// OUTPUT: none.
function sendTypingStart() {
    if (outboundSuppressed) return;
    if (!chatState.activeUserId || !chatState.activeChatId) return;
    if (!wsClient) return;
    wsClient.send('typing', { to: chatState.activeUserId, chat_id: chatState.activeChatId });
    outboundActive = true;
}

// FUNCTION: sendTypingStop
// PURPOSE: Sends a typing-stop WS event for the active chat peer.
// INPUT: none (reads chatState.activeUserId/chatState.activeChatId).
// OUTPUT: none.
function sendTypingStop() {
    if (!chatState.activeUserId || !chatState.activeChatId) return;
    if (!wsClient) return;
    wsClient.send('typing_stop', { to: chatState.activeUserId, chat_id: chatState.activeChatId });
    outboundActive = false;
}

// FUNCTION: throttledTypingStart
// PURPOSE: Throttled wrapper to limit outbound typing-start frequency.
// INPUT: none (closure over sendTypingStart).
// OUTPUT: none.
const throttledTypingStart = throttle(sendTypingStart, OUTBOUND_THROTTLE_MS);

// FUNCTION: scheduleOutboundIdleStop
// PURPOSE: Arms/refreshes the idle timer that emits typing-stop.
// INPUT: none.
// OUTPUT: none.
function scheduleOutboundIdleStop() {
    if (outboundIdleTimer) clearTimeout(outboundIdleTimer);
    outboundIdleTimer = setTimeout(() => {
        outboundIdleTimer = null;
        if (outboundActive) sendTypingStop();
    }, OUTBOUND_IDLE_MS);
}

// FUNCTION: showTypingIndicator
// PURPOSE: Renders and shows the typing UI for the given nickname.
// INPUT: nickname (string).
// OUTPUT: none.
function showTypingIndicator(nickname) {
    const el = els.chatTyping();
    if (!el) return;
    el.innerHTML = `
        <div class="typing-bubble">
            <span class="typing-name">${nickname}</span>
            <span class="typing-label">is typing</span>
            <span class="typing-dots"><span></span><span></span><span></span></span>
        </div>
    `;
    el.classList.remove('hidden');
    inboundActive = true;
}

// FUNCTION: clearTypingIndicator
// PURPOSE: Hides and clears the typing UI.
// INPUT: none.
// OUTPUT: none.
export function clearTypingIndicator() {
    const el = els.chatTyping();
    if (!el) return;
    el.classList.add('hidden');
    el.innerHTML = '';
    inboundActive = false;
}

// FUNCTION: resetInboundTimer
// PURPOSE: Resets the inbound auto-hide timer for typing UI.
// INPUT: none.
// OUTPUT: none.
function resetInboundTimer() {
    if (inboundTimer) clearTimeout(inboundTimer);
    inboundTimer = setTimeout(() => {
        inboundTimer = null;
        clearTypingIndicator();
    }, INBOUND_HIDE_MS);
}

// FUNCTION: bindTypingInput
// PURPOSE: Binds input/blur listeners to emit typing events.
// INPUT: none.
// OUTPUT: none.
export function bindTypingInput() {
    const input = els.chatInput();
    if (!input) return;
    input.addEventListener('input', () => {
        if (!chatState.activeUserId || !chatState.activeChatId) return;
        const hasText = (input.value || '').trim().length > 0;
        if (!hasText) {
            if (outboundActive) sendTypingStop();
            if (outboundIdleTimer) {
                clearTimeout(outboundIdleTimer);
                outboundIdleTimer = null;
            }
            return;
        }
        outboundSuppressed = false;
        throttledTypingStart();
        scheduleOutboundIdleStop();
    });
    input.addEventListener('blur', () => {
        if (outboundActive) sendTypingStop();
    });
}

// FUNCTION: stopTypingOutbound
// PURPOSE: Clears outbound timers and sends a typing-stop if active.
// INPUT: none.
// OUTPUT: none.
export function stopTypingOutbound() {
    if (outboundIdleTimer) {
        clearTimeout(outboundIdleTimer);
        outboundIdleTimer = null;
    }
    if (outboundActive) sendTypingStop();
    outboundSuppressed = true;
}

// FUNCTION: handleTyping
// PURPOSE: Handles inbound typing events and displays UI for active chat.
// INPUT: payload (object with chat_id, from_id, from_nickname).
// OUTPUT: none.
export function handleTyping(payload) {
    if (!payload || !payload.chat_id || !payload.from_id) return;
    const user = Store.getState().user || {};
    if (payload.from_id === user.id) return;
    if (payload.chat_id !== chatState.activeChatId) return;
    if (payload.from_id !== chatState.activeUserId) return;

    const nickname = payload.from_nickname || chatState.activeNickname || 'User';
    showTypingIndicator(nickname);
    resetInboundTimer();
}

// FUNCTION: handleTypingStop
// PURPOSE: Handles inbound typing-stop events and hides UI when relevant.
// INPUT: payload (object with chat_id, from_id).
// OUTPUT: none.
export function handleTypingStop(payload) {
    if (!payload || !payload.chat_id || !payload.from_id) return;
    const user = Store.getState().user || {};
    if (payload.from_id === user.id) return;
    if (payload.chat_id !== chatState.activeChatId) return;
    if (payload.from_id !== chatState.activeUserId) return;
    if (inboundTimer) {
        clearTimeout(inboundTimer);
        inboundTimer = null;
    }
    if (inboundActive) clearTypingIndicator();
}

// FUNCTION: resetTypingState
// PURPOSE: Clears outbound/inbound timers and hides typing UI.
// INPUT: none.
// OUTPUT: none.
export function resetTypingState() {
    stopTypingOutbound();
    if (inboundTimer) {
        clearTimeout(inboundTimer);
        inboundTimer = null;
    }
    clearTypingIndicator();
}
