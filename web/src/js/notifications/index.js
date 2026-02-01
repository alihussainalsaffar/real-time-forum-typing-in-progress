// FILE: web/src/js/notifications/index.js
// PURPOSE: Transient notification rendering.

const DEFAULT_TIMEOUT_MS = 3600;

// pushNotification adds a temporary notification to the stack.
export function pushNotification(title, message, timeoutMs = DEFAULT_TIMEOUT_MS) {
    const stack = document.getElementById('notification-stack');
    if (!stack) return;

    const item = document.createElement('div');
    item.className = 'notification';
    item.innerHTML = `
        <div class="notification-title">${title}</div>
        <div class="notification-body">${message}</div>
    `;

    stack.appendChild(item);

    const cleanupMs = Math.max(timeoutMs + 500, 4000);
    setTimeout(() => {
        if (item && item.parentNode) {
            item.parentNode.removeChild(item);
        }
    }, cleanupMs);
}
