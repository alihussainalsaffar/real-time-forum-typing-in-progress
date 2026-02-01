/**
 * FILE: web/js/auth/login.js
 * PURPOSE: Handles login flow.
 */

import { Router } from '../router/index.js';
import { Store } from '../store/index.js';
import { showTemporaryMessage, showToast } from '../utils/index.js';
import { broadcastLogin } from './session_sync.js';
import { validateLoginFields } from './validation.js';

/**
 * FUNCTION: handleLogin
 * PURPOSE: Collects form data and asks the server to log the user in.
 */
// handleLogin posts credentials to /api/login, stores user, and navigates to feed.
export async function handleLogin(e) {
    e.preventDefault(); // Stop the page from refreshing

    // Get values from input fields
    const identifier = document.getElementById('login-identifier').value;
    const password = document.getElementById('login-password').value;
    const errorDiv = document.getElementById('login-error');

    const validation = validateLoginFields({ identifier, password });
    if (validation.error) {
        showTemporaryMessage(errorDiv, validation.error, 'error');
        return;
    }

    try {
        // Send a POST request to our Go backend
        const res = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(validation.values)
        });

        if (res.ok) {
            // Success! Hide errors and fetch our new user profile
            errorDiv.classList.add('hidden');

            try {
                const meRes = await fetch('/api/me');
                if (meRes.ok) {
                    const user = await meRes.json();
                    Store.setState({ user }); // Save user to memory
                    broadcastLogin();
                }
            } catch (fetchErr) {
                console.error("Failed to fetch user profile", fetchErr);
            }

            // Take the user to the main Feed page
            showToast("Login successful!", "success");
            Router.navigateTo('feed');
        } else {
            // Show error message from server
            const txt = await res.text();
            showTemporaryMessage(errorDiv, txt || "Login failed", 'error');
        }
    } catch (err) {
        showTemporaryMessage(errorDiv, "Connection error", 'error');
    }
}
