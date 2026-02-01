// FILE: .\web\src\js\forum\feed.js
// PURPOSE: Forum: Feed.

import { Router } from '../router/index.js';
import { buildReactionBar } from './reactions.js';

// addPostToFeed prepends a new post card to the feed list.
export function addPostToFeed(p) {
    const container = document.getElementById('posts-container');
    const el = document.createElement('div');
    el.className = 'post-item card post-card new-post-animate';
    el.style.animation = "fadeIn 0.5s";
    el.innerHTML = `<h3>${p.title}</h3><div class="post-meta"><span>By ${p.author}</span><span>Just now</span></div><p>${p.content.substring(0, 100)}...</p>`;
    const reactionBar = buildReactionBar({ kind: 'post', id: p.id, likes: p.likes || 0, dislikes: p.dislikes || 0, userReaction: p.user_reaction || 0 });
    el.appendChild(reactionBar);
    el.addEventListener('click', () => Router.navigateTo('post-detail', { id: p.id }));
    container.prepend(el);
}

// loadPosts fetches posts with optional category filter and paging.
export async function loadPosts(offset = 0, clear = false, categoryId = "") {
    const container = document.getElementById('posts-container');
    const btnLoadMore = document.getElementById('btn-load-more');
    const limit = 10;
    if (!clear && categoryId === "") {
        const filterEl = document.getElementById('category-filter');
        if (filterEl) categoryId = filterEl.value;
    }
    if (clear) {
        container.innerHTML = "Loading...";
        if (btnLoadMore) btnLoadMore.classList.remove('hidden');
    }
    try {
        let url = `/api/posts?offset=${offset}`;
        if (categoryId) url += `&category_id=${categoryId}`;
        const res = await fetch(url);
        if (res.status === 500) {
            Router.navigateTo('500');
            return;
        }
        const posts = await res.json();
        if (clear) container.innerHTML = "";
        if (posts && posts.length > 0) {
            posts.forEach(p => container.appendChild(buildPostElement(p)));
            if (posts.length < limit && btnLoadMore) btnLoadMore.classList.add('hidden');
        } else {
            if (btnLoadMore) btnLoadMore.classList.add('hidden');
            if (clear) container.innerHTML = "<p style='text-align:center; padding: 20px; color: var(--muted)'>No posts yet.</p>";
        }
    } catch (e) {
        console.error(e);
        if (btnLoadMore) btnLoadMore.classList.add('hidden');
    }
}

// buildPostElement builds a feed card DOM element for a post.
function buildPostElement(p) {
    const el = document.createElement('div');
    el.className = 'post-item card post-card';
    el.innerHTML = `<h3>${p.title}</h3><div class="post-meta"><span>By ${p.author}</span><span>${new Date(p.created_at || Date.now()).toLocaleDateString()}</span></div><p>${p.content.substring(0, 100)}...</p>`;
    const reactionBar = buildReactionBar({ kind: 'post', id: p.id, likes: p.likes || 0, dislikes: p.dislikes || 0, userReaction: p.user_reaction || 0 });
    el.appendChild(reactionBar);
    el.addEventListener('click', () => Router.navigateTo('post-detail', { id: p.id }));
    return el;
}

