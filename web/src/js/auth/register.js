// FILE: .\web\src\js\auth\register.js
// PURPOSE: Auth: Register.

import { Router } from '../router/index.js';
import { Store } from '../store/index.js';
import { showTemporaryMessage, showToast } from '../utils/index.js';
import { validateRegisterFields } from './validation.js';

// handleRegister validates registration input and posts to /api/register.
export async function handleRegister(e) {
    e.preventDefault();
    const nickname = document.getElementById('reg-nickname').value;
    const age = document.getElementById('reg-age').value;
    const gender = document.getElementById('reg-gender').value;
    const first_name = document.getElementById('reg-firstname').value;
    const last_name = document.getElementById('reg-lastname').value;
    const email = document.getElementById('reg-email').value;
    const password = document.getElementById('reg-password').value;
    const confirm_password = document.getElementById('reg-confirm-password').value;
    const errorDiv = document.getElementById('register-error');

    const validation = validateRegisterFields({
        nickname,
        age,
        gender,
        first_name,
        last_name,
        email,
        password,
        confirm_password
    });
    if (validation.error) {
        showTemporaryMessage(errorDiv, validation.error, 'error');
        return;
    }

    try {
        const res = await fetch('/api/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(validation.values)
        });
        if (res.ok) {
            errorDiv.classList.add('hidden');
            try {
                const meRes = await fetch('/api/me');
                if (meRes.ok) {
                    const user = await meRes.json();
                    Store.setState({ user });
                }
            } catch (_) { }
            showToast("Account created successfully!", "success");
            Router.navigateTo('feed');
        } else {
            const txt = await res.text();
            showTemporaryMessage(errorDiv, txt || "Registration failed", 'error');
        }
    } catch (err) {
        showTemporaryMessage(errorDiv, err.message, 'error');
    }
}

