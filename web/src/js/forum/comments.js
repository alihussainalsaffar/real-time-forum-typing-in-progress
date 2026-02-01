// FILE: .\web\src\js\forum\comments.js
// PURPOSE: Forum: Comments.

import { Store } from '../store/index.js';
import { buildReactionBar } from './reactions.js';

// addCommentToView appends a comment element to the open post view.
export function addCommentToView(c) {
    const container = document.getElementById('comments-container');
    if (container.children.length > 0 && container.children[0].textContent === "No comments yet.") {
        container.innerHTML = "";
    }
    container.appendChild(buildCommentElement(c, true));
}

// loadComments fetches comments for a post and renders them.
export async function loadComments(postID) {
    const container = document.getElementById('comments-container');
    container.innerHTML = "Loading comments...";
    try {
        const res = await fetch(`/api/posts/${postID}/comments`);
        const comments = await res.json();
        container.innerHTML = "";
        if (comments && comments.length > 0) {
            comments.forEach(c => container.appendChild(buildCommentElement(c, false)));
        } else {
            container.innerHTML = "<p style='color:var(--muted)'>No comments yet.</p>";
        }
    } catch (e) {
        container.innerHTML = "Error loading comments";
    }
}

// handleCreateComment posts a new comment and refreshes the comment list.
export async function handleCreateComment(e) {
    e.preventDefault();
    const content = document.getElementById('comment-content').value;
    const postID = Store.getState().params.id;
    if (!postID) return;
    try {
        const res = await fetch(`/api/posts/${postID}/comments`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ content })
        });
        if (res.ok) {
            document.getElementById('comment-content').value = "";
            loadComments(postID);
        }
    } catch (e) {
        console.error(e);
    }
}

// buildCommentElement builds a comment DOM element with reaction bar.
function buildCommentElement(c, animate) {
    const el = document.createElement('div');
    el.className = 'comment-item';
    if (animate) el.style.animation = "fadeIn 0.5s";
    const dateStr = c.created_at ? new Date(c.created_at).toLocaleString() : animate ? "Just now" : "";
    el.innerHTML = `<div class="comment-header"><span class="comment-author">${c.author}</span><span class="comment-date">${dateStr}</span></div><div class="comment-body">${c.content}</div>`;
    const reactionBar = buildReactionBar({ kind: 'comment', id: c.id, likes: c.likes || 0, dislikes: c.dislikes || 0, userReaction: c.user_reaction || 0 });
    el.appendChild(reactionBar);
    return el;
}

