/**
 * FILE: web/js/auth/logout.js
 * PURPOSE: Handles logout flow.
 */

import { Router } from '../router/index.js';
import { Store } from '../store/index.js';

function clearLoginFields() {
    const identifier = document.getElementById('login-identifier');
    const password = document.getElementById('login-password');
    const errorDiv = document.getElementById('login-error');
    if (identifier) identifier.value = '';
    if (password) password.value = '';
    if (errorDiv) {
        errorDiv.textContent = '';
        errorDiv.classList.add('hidden');
    }
}

/**
 * FUNCTION: handleLogout
 * PURPOSE: Tells the server to destroy our session and clears local memory.
 */
// handleLogout posts to /api/logout and clears local user state.
export async function handleLogout() {
    try {
        await fetch('/api/logout', { method: 'POST' });
        // Wipe local user data
        Store.setState({ user: null });
        clearLoginFields();
        // Go back to login screen
        Router.navigateTo('login');
    } catch (err) {
        console.error("Logout error", err);
        clearLoginFields();
    }
}
