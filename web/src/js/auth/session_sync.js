/**
 * FILE: web/js/auth/session_sync.js
 * PURPOSE: Cross-tab session sync (login/logout).
 */

import { Router } from '../router/index.js';
import { Store } from '../store/index.js';

const CHANNEL_NAME = 'rtf_session_sync';
const STORAGE_LOGIN_KEY = 'rtf_session_login';

let channel = null;

// initSessionSync wires cross-tab signals for login state.
export function initSessionSync() {
    if ('BroadcastChannel' in window) {
        channel = new BroadcastChannel(CHANNEL_NAME);
        channel.onmessage = (event) => handleSignal(event.data);
    }
    window.addEventListener('storage', (event) => {
        if (event.key === STORAGE_LOGIN_KEY && event.newValue) {
            handleSignal({ type: 'login', ts: Number(event.newValue) || Date.now() });
        }
    });
}

// broadcastLogin notifies other tabs that a login just happened.
export function broadcastLogin() {
    const payload = { type: 'login', ts: Date.now() };
    if (channel) {
        channel.postMessage(payload);
    }
    try {
        localStorage.setItem(STORAGE_LOGIN_KEY, String(payload.ts));
    } catch (err) {
        // Ignore storage failures (privacy mode, quota, etc.)
    }
}

async function handleSignal(payload) {
    if (!payload || payload.type !== 'login') return;
    if (Store.getState().user) return;
    try {
        const res = await fetch('/api/me');
        if (!res.ok) return;
        const user = await res.json();
        Store.setState({ user });
        Router.navigateTo('feed');
    } catch (err) {
        console.error('Failed to sync login', err);
    }
}
