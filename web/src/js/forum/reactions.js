// FILE: .\web\src\js\forum\reactions.js
// PURPOSE: Forum: Reactions.

import { showToast } from '../utils/index.js';

// buildReactionBar builds like/dislike reaction controls for a post or comment.
export function buildReactionBar({ kind, id, likes = 0, dislikes = 0, userReaction = 0 }) {
    const bar = document.createElement('div');
    bar.className = 'reaction-bar';
    if (kind === 'post') bar.dataset.postId = id; else bar.dataset.commentId = id;
    const likeBtn = document.createElement('button');
    likeBtn.type = 'button';
    likeBtn.className = `reaction-btn like${userReaction === 1 ? ' active' : ''}`;
    likeBtn.innerHTML = `Like <span class="reaction-count" data-count="like">${likes}</span>`;
    likeBtn.addEventListener('click', (e) => { e.stopPropagation(); submitReaction(kind, id, 1); });
    const dislikeBtn = document.createElement('button');
    dislikeBtn.type = 'button';
    dislikeBtn.className = `reaction-btn dislike${userReaction === -1 ? ' active' : ''}`;
    dislikeBtn.innerHTML = `Dislike <span class="reaction-count" data-count="dislike">${dislikes}</span>`;
    dislikeBtn.addEventListener('click', (e) => { e.stopPropagation(); submitReaction(kind, id, -1); });
    bar.appendChild(likeBtn);
    bar.appendChild(dislikeBtn);
    return bar;
}

// updatePostReactionUI updates post reaction counts in the DOM.
export function updatePostReactionUI(postId, likes, dislikes, userReaction) {
    document.querySelectorAll(`.reaction-bar[data-post-id="${postId}"]`).forEach((bar) => updateReactionBar(bar, likes, dislikes, userReaction));
}

// updateCommentReactionUI updates comment reaction counts in the DOM.
export function updateCommentReactionUI(commentId, likes, dislikes, userReaction) {
    document.querySelectorAll(`.reaction-bar[data-comment-id="${commentId}"]`).forEach((bar) => updateReactionBar(bar, likes, dislikes, userReaction));
}

// updateReactionBar updates counts and active state for a reaction bar.
function updateReactionBar(bar, likes, dislikes, userReaction) {
    const likeCount = bar.querySelector('[data-count="like"]');
    const dislikeCount = bar.querySelector('[data-count="dislike"]');
    if (likeCount) likeCount.textContent = likes;
    if (dislikeCount) dislikeCount.textContent = dislikes;
    if (userReaction !== undefined && userReaction !== null) {
        const likeBtn = bar.querySelector('.reaction-btn.like');
        const dislikeBtn = bar.querySelector('.reaction-btn.dislike');
        if (likeBtn) likeBtn.classList.toggle('active', userReaction === 1);
        if (dislikeBtn) dislikeBtn.classList.toggle('active', userReaction === -1);
    }
}

// submitReaction posts a reaction and updates UI with response counts.
async function submitReaction(kind, id, reaction) {
    const endpoint = kind === 'post' ? `/api/posts/${id}/reactions` : `/api/comments/${id}/reactions`;
    try {
        const res = await fetch(endpoint, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ reaction })
        });
        if (!res.ok) {
            showToast("Failed to update reaction", "error");
            return;
        }
        const data = await res.json();
        if (kind === 'post') updatePostReactionUI(id, data.likes, data.dislikes, data.user_reaction);
        else updateCommentReactionUI(id, data.likes, data.dislikes, data.user_reaction);
    } catch (e) {
        console.error(e);
        showToast("Failed to update reaction", "error");
    }
}

