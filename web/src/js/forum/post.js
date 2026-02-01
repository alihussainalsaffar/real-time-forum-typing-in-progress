/**
 * FILE: web/js/forum/post.js
 * PURPOSE: Post detail loading.
 */

import { buildReactionBar } from './reactions.js';

/**
 * FUNCTION: loadPost
 * PURPOSE: Fetches and displays the full content of a single post.
 */
// loadPost fetches a post by ID and renders the detail view.
export async function loadPost(id) {
    const container = document.getElementById('single-post-content');
    container.innerHTML = "Loading post...";
    try {
        const res = await fetch(`/api/posts/${id}`);
        if (!res.ok) throw new Error("Not found");
        const p = await res.json();

        const catSpans = p.categories ? p.categories.map(c => `<span>${c.name}</span>`).join("") : "";

        container.innerHTML = `
            <h2>${p.title}</h2>
            <div class="post-meta">
                <span>By ${p.author}</span>
                <div class="post-categories" style="display:inline-block">${catSpans}</div>
            </div>
            <div class="post-reaction-slot"></div>
            <hr style="margin: 15px 0; border: 0; border-top: 1px solid var(--border);">
            <p style="white-space: pre-wrap; line-height: 1.6;">${p.content}</p>
        `;
        const reactionSlot = container.querySelector('.post-reaction-slot');
        if (reactionSlot) {
            reactionSlot.appendChild(buildReactionBar({ kind: 'post', id: p.id, likes: p.likes || 0, dislikes: p.dislikes || 0, userReaction: p.user_reaction || 0 }));
        }
    } catch (e) {
        container.innerHTML = "Post not found.";
    }
}
