// getMessageTime extracts a numeric timestamp for sorting.
function getMessageTime(item) {
    if (!item || !item.last_message_at) return 0;
    const t = Date.parse(item.last_message_at);
    return Number.isNaN(t) ? 0 : t;
}

// compareByNickname compares chat summaries by nickname, then ID.
function compareByNickname(a, b) {
    const nameA = (a.participant_nickname || '').toLowerCase();
    const nameB = (b.participant_nickname || '').toLowerCase();
    if (nameA < nameB) return -1;
    if (nameA > nameB) return 1;
    return String(a.participant_id || '').localeCompare(String(b.participant_id || ''));
}

// sortByRecentMessage sorts chats by latest message time, then nickname.
export function sortByRecentMessage(items = []) {
    items.sort((a, b) => {
        const timeA = getMessageTime(a);
        const timeB = getMessageTime(b);
        if (timeA && timeB && timeA !== timeB) return timeB - timeA;
        if (timeA && !timeB) return -1;
        if (!timeA && timeB) return 1;
        return compareByNickname(a, b);
    });
}
