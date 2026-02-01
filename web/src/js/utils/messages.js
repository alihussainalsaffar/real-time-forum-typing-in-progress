/**
 * FILE: web/js/utils/messages.js
 * PURPOSE: Temporary message helper for inline alerts.
 */

import { MESSAGE_TIMEOUT_MS } from './constants.js';

/**
 * FUNCTION: showTemporaryMessage
 * PURPOSE: Shows an error message inside a specific element (like a red box under a form field),
 *          then makes it disappear after a few seconds.
 * @param {HTMLElement} element - The div where the message should appear.
 * @param {string} message - The error text.
 */
export function showTemporaryMessage(element, message, type = 'error') {
    if (!element) return;

    // 1. Set text and ensure it's visible
    element.textContent = message;
    element.className = `alert alert--${type} fade-item visible`;

    // 2. CLEANUP: If there was a message already disappearing, cancel its timers.
    // This prevents one message from "hiding" another message prematurely.
    if (element.dataset.timer) clearTimeout(parseInt(element.dataset.timer));
    if (element.dataset.timer2) clearTimeout(parseInt(element.dataset.timer2));

    element.classList.remove('hidden');
    void element.offsetWidth; // Force reflow
    element.classList.add('visible');

    // 3. START FADE OUT: After the configured timeout, start the fading animation
    const t1 = setTimeout(() => {
        element.classList.remove('visible'); // Matches CSS transition for opacity

        // 4. FULL HIDE: After the 0.5s animation finishes, set display: none
        const t2 = setTimeout(() => {
            element.classList.add('hidden');
            element.textContent = '';
        }, 500);

        element.dataset.timer2 = t2;
    }, MESSAGE_TIMEOUT_MS);

    // Save the timer IDs so we can cancel them if needed (see step 2)
    element.dataset.timer = t1;
}
