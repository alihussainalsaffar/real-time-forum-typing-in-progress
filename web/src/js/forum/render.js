// FILE: .\web\src\js\forum\render.js
// PURPOSE: Forum: Render.

import { loadCategories, loadFilterCategories } from './categories.js';
import { loadPosts } from './feed.js';
import { loadPost } from './post.js';
import { loadComments } from './comments.js';

// renderFeed loads the feed view with current filters applied.
export function renderFeed() {
    loadFilterCategories();
    const filter = document.getElementById('category-filter');
    const value = filter ? filter.value : "";
    loadPosts(0, true, value);
}

// renderCreatePost prepares the create-post view and loads categories.
export function renderCreatePost() {
    loadCategories();
}

// renderPostDetail loads a post and its comments for the detail view.
export function renderPostDetail(id) {
    if (!id) return;
    loadPost(id);
    loadComments(id);
}

