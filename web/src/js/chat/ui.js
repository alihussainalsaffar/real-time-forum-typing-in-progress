import { els } from './elements.js';
import { resetChatState } from './state.js';
import { startChatByNickname } from './list_api.js';
import { openThread } from './thread_open.js';
import { chatState } from './state.js';
import { renderChatList } from './list_render.js';
import { markChatRead } from './thread_query.js';
import { handleScrollLoad } from './thread_state.js';
import { sendMessage } from './send.js';
import { debounce } from './utils.js';
import { bindTypingInput, resetTypingState } from './typing.js';

// bindUI binds chat form, back, start, and scroll handlers.
export function bindUI() {
    const form = els.chatForm();
    if (form) {
        form.addEventListener('submit', (e) => {
            e.preventDefault();
            sendMessage();
        });
    }
    bindTypingInput();
    const input = els.chatInput();
    if (input) {
        input.addEventListener('keydown', (e) => {
            if (e.key !== 'Enter' || e.shiftKey) return;
            e.preventDefault();
            sendMessage();
        });
    }
    const back = els.chatBack();
    if (back) {
        back.addEventListener('click', async () => {
            const chatId = chatState.activeChatId;
            openThread(null, '', null);
            if (chatId) {
                const idx = chatState.chatSummaries.findIndex(c => c.id === chatId);
                if (idx >= 0) {
                    chatState.chatSummaries[idx] = { ...chatState.chatSummaries[idx], unread_count: 0 };
                    renderChatList();
                }
                await markChatRead(chatId);
            }
        });
    }
    const startBtn = els.startBtn();
    if (startBtn) {
        startBtn.addEventListener('click', startChatByNickname);
    }
    const msgs = els.chatMessages();
    if (msgs) {
        // Debounce prevents repeated loads while the user is still scrolling.
        msgs.addEventListener('scroll', debounce(handleScrollLoad, 150), { passive: true });
    }
}

// resetChatUI clears chat UI state and returns to list view.
export function resetChatUI() {
    resetChatState();
    const list = els.list();
    if (list) list.innerHTML = '';
    const msgs = els.chatMessages();
    if (msgs) msgs.innerHTML = '';
    resetTypingState();
    openThread(null, '', null);
}
