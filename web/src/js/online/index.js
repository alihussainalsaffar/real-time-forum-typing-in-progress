// FILE: web/src/js/online/index.js
// PURPOSE: Online users panel rendering and updates.

import { Store } from '../store/index.js';

const state = {
    users: [],
    byId: {}
};

// setOnlineUsers replaces the list and rebuilds the lookup map.
function setOnlineUsers(users = []) {
    state.users = users;
    state.byId = {};
    users.forEach((u) => {
        if (u && u.id) state.byId[u.id] = u;
    });
    renderOnlineUsers();
}

// renderOnlineUsers renders the online user list and empty states.
function renderOnlineUsers() {
    const listEl = document.getElementById('online-users-list');
    const emptyEl = document.getElementById('online-users-empty');
    const guestEl = document.getElementById('online-users-guest');
    const countEl = document.getElementById('online-users-count');
    if (!listEl || !emptyEl || !guestEl || !countEl) return;

    const loggedIn = Store.isLoggedIn();
    guestEl.classList.toggle('hidden', loggedIn);
    emptyEl.classList.toggle('hidden', !loggedIn || state.users.length > 0);
    countEl.textContent = String(loggedIn ? state.users.length : 0);

    listEl.innerHTML = '';
    if (!loggedIn) return;

    state.users.forEach((u) => {
        const item = document.createElement('div');
        item.className = 'online-item';
        item.innerHTML = `
            <span class="online-dot"></span>
            <span class="online-name">${u.nickname || u.id}</span>
        `;
        listEl.appendChild(item);
    });
}

// fetchOnlineUsers loads the current online user list from the API.
async function fetchOnlineUsers() {
    if (!Store.isLoggedIn()) {
        setOnlineUsers([]);
        return;
    }
    try {
        const res = await fetch('/api/online-users');
        if (!res.ok) return;
        const users = await res.json();
        setOnlineUsers(Array.isArray(users) ? users : []);
    } catch (err) {
        // Keep last known list on transient errors.
    }
}

// handlePresenceUpdate applies incremental presence changes.
function handlePresenceUpdate(payload) {
    if (!payload || !payload.user_id || !Store.isLoggedIn()) return;
    if (payload.online) {
        if (!state.byId[payload.user_id]) {
            fetchOnlineUsers();
        }
    } else if (state.byId[payload.user_id]) {
        delete state.byId[payload.user_id];
        state.users = state.users.filter((u) => u.id !== payload.user_id);
        renderOnlineUsers();
    }
}

// handlePresenceSnapshot refreshes the list based on current online state.
function handlePresenceSnapshot() {
    if (!Store.isLoggedIn()) return;
    fetchOnlineUsers();
}

// initOnline wires store and WS presence updates to the online users panel.
export function initOnline(wsClient) {
    renderOnlineUsers();

    Store.subscribe((s) => {
        if (s.user) {
            fetchOnlineUsers();
        } else {
            setOnlineUsers([]);
        }
    });

    if (wsClient) {
        wsClient.on('presence', handlePresenceUpdate);
        wsClient.on('presence_snapshot', handlePresenceSnapshot);
    }
}
