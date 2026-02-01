/**
 * FILE: web/js/forum/create-post.js
 * PURPOSE: Post creation form logic.
 */

import { Router } from '../router/index.js';
import { showToast, showTemporaryMessage } from '../utils/index.js';

/**
 * FUNCTION: handleCreatePost
 * PURPOSE: Collects form data and sends a POST request to create a new topic.
 */
// handleCreatePost submits a post create request and navigates to feed.
export async function handleCreatePost(e) {
    e.preventDefault();
    const title = document.getElementById('post-title').value;
    const content = document.getElementById('post-content').value;
    const errorDiv = document.getElementById('create-post-error');

    // Get all checked categories
    const cats = Array.from(document.querySelectorAll('#post-categories input:checked')).map(i => i.value);

    // Validation
    if (cats.length === 0) {
        showTemporaryMessage(errorDiv, "you must select at least one category before creating the post");
        return;
    }

    try {
        const res = await fetch('/api/posts', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ title, content, category_ids: cats })
        });
        if (res.ok) {
            showToast("Post created successfully!", "success");
            document.getElementById('create-post-form').reset();
            Router.navigateTo('feed');
        } else {
            const txt = await res.text();
            showTemporaryMessage(errorDiv, txt || "Error creating post");
        }
    } catch (e) {
        console.error(e);
        showTemporaryMessage(errorDiv, "An unexpected error occurred");
    }
}
