/**
 * FILE: web/js/auth/index.js
 * PURPOSE: Wires auth UI events to handlers.
 */

import { Router } from '../router/index.js';
import { handleLogin } from './login.js';
import { handleRegister } from './register.js';
import { handleLogout } from './logout.js';

/**
 * FUNCTION: initAuth
 * PURPOSE: Sets up "Click" and "Submit" listeners for all things related to account.
 */
// initAuth wires auth UI navigation and form submit handlers.
export function initAuth() {
    // 1. NAVIGATION: Handle "Back to Login" or "Go to Register" links
    const linkRegister = document.getElementById('link-register');
    if (linkRegister) linkRegister.addEventListener('click', (e) => {
        e.preventDefault();
        Router.navigateTo('register');
    });

    const linkLogin = document.getElementById('link-login');
    if (linkLogin) linkLogin.addEventListener('click', (e) => {
        e.preventDefault();
        Router.navigateTo('login');
    });

    // 2. LOGOUT: Handle clicking the logout button
    const btnLogout = document.getElementById('nav-logout');
    if (btnLogout) btnLogout.addEventListener('click', handleLogout);

    // 3. FORMS: Handle the actual submission of Login/Register forms
    const loginForm = document.getElementById('login-form');
    if (loginForm) loginForm.addEventListener('submit', handleLogin);

    const registerForm = document.getElementById('register-form');
    if (registerForm) registerForm.addEventListener('submit', handleRegister);
}
