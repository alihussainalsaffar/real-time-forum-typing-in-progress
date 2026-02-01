// FILE: .\web\src\js\forum\init_ui.js
// PURPOSE: Forum: Init Ui.

import { Router } from '../router/index.js';
import { loadPosts } from './feed.js';
import { handleCreatePost } from './create-post.js';
import { handleCreateComment } from './comments.js';

// initForumUI binds forum UI events for creating posts and filters.
export function initForumUI() {
    const btnFeed = document.getElementById('nav-feed');
    if (btnFeed) btnFeed.addEventListener('click', () => Router.navigateTo('feed'));

    const btnCreate = document.getElementById('nav-create');
    if (btnCreate) btnCreate.addEventListener('click', () => Router.navigateTo('create-post'));

    const btnLoadMore = document.getElementById('btn-load-more');
    if (btnLoadMore) btnLoadMore.addEventListener('click', () => {
        const currentCount = document.querySelectorAll('.post-item').length;
        loadPosts(currentCount, false);
    });

    const btnBackHome = document.getElementById('btn-create-back-home');
    if (btnBackHome) btnBackHome.addEventListener('click', () => Router.navigateTo('feed'));

    const btnBack = document.getElementById('btn-back-feed');
    if (btnBack) btnBack.addEventListener('click', () => Router.navigateTo('feed'));

    const createForm = document.getElementById('create-post-form');
    if (createForm) createForm.addEventListener('submit', handleCreatePost);

    const commentForm = document.getElementById('create-comment-form');
    if (commentForm) commentForm.addEventListener('submit', handleCreateComment);

    const filterSelect = document.getElementById('category-filter');
    if (filterSelect) {
        filterSelect.addEventListener('change', (e) => {
            loadPosts(0, true, e.target.value);
        });
    }
}

