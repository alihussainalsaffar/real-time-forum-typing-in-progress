/**
 * FILE: web/js/utils/toast.js
 * PURPOSE: Toast notification helper.
 */

import { MESSAGE_TIMEOUT_MS } from './constants.js';

/**
 * FUNCTION: showToast
 * PURPOSE: Shows a small floating notification at the bottom of the screen.
 * @param {string} message - The text to display.
 * @param {string} type - 'success' or 'error' (affects color).
 */
export function showToast(message, type = 'success') {
    const toast = document.getElementById('toast');
    const toastMsg = document.getElementById('toast-message');

    if (!toast || !toastMsg) return;

    // 1. Set the text and the visual style (CSS class)
    toastMsg.textContent = message;
    toastMsg.className = `alert alert--${type}`;

    // 2. Reset any previous animations
    toast.classList.remove('show', 'fade-out');

    // 3. Force the browser to "think" (reflow) so the animation restarts smoothly
    void toast.offsetWidth;

    // 4. Show the toast
    toast.classList.add('show');

    // 5. Hide the toast automatically after the configured timeout
    setTimeout(() => {
        toast.classList.remove('show');
    }, MESSAGE_TIMEOUT_MS);
}
