// FILE: .\web\src\js\chat\elements.js
// PURPOSE: Chat: Elements.

export const els = {
    list: () => document.getElementById('chat-list'),
    listEmpty: () => document.getElementById('chat-list-empty'),
    threadView: () => document.getElementById('chat-thread-view'),
    listView: () => document.getElementById('chat-list-view'),
    chatMessages: () => document.getElementById('chat-messages'),
    chatInput: () => document.getElementById('chat-input'),
    chatForm: () => document.getElementById('chat-form'),
    chatBack: () => document.getElementById('chat-back-btn'),
    chatActiveName: () => document.getElementById('chat-active-name'),
    startInput: () => document.getElementById('chat-start-nickname'),
    startBtn: () => document.getElementById('chat-start-btn'),
    chatTyping: () => document.getElementById('chat-typing')
};

