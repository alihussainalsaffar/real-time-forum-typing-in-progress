// throttle limits how often a function can run.
export function throttle(fn, wait) {
    let last = 0;
    let timeout;
    return (...args) => {
        const now = Date.now();
        const remaining = wait - (now - last);
        if (remaining <= 0) {
            if (timeout) {
                clearTimeout(timeout);
                timeout = null;
            }
            last = now;
            fn(...args);
        } else if (!timeout) {
            timeout = setTimeout(() => {
                last = Date.now();
                timeout = null;
                fn(...args);
            }, remaining);
        }
    };
}

// debounce delays execution until the user stops triggering events.
export function debounce(fn, wait) {
    let timeout;
    return (...args) => {
        if (timeout) clearTimeout(timeout);
        timeout = setTimeout(() => fn(...args), wait);
    };
}

// escapeHtml escapes HTML to prevent XSS in message rendering.
export function escapeHtml(str = '') {
    return str.replace(/[&<>"']/g, (c) => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#39;'
    }[c] || c));
}

// formatTime formats a timestamp into a short time string.
export function formatTime(ts) {
    const d = new Date(ts);
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

// formatDateTime formats a timestamp into a readable date+time string.
export function formatDateTime(ts) {
    const d = new Date(ts);
    if (Number.isNaN(d.getTime())) return '';
    const date = d.toLocaleDateString([], { year: 'numeric', month: 'short', day: '2-digit' });
    const time = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    return `${date} ${time}`;
}
