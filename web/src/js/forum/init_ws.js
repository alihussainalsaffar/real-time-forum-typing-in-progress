// FILE: .\web\src\js\forum\init_ws.js
// PURPOSE: Forum: Init Ws.

import { Store } from '../store/index.js';
import { addPostToFeed } from './feed.js';
import { addCommentToView } from './comments.js';
import { updatePostReactionUI, updateCommentReactionUI } from './reactions.js';

// initForumWS subscribes to WS updates for posts, comments, and reactions.
export function initForumWS(wsClient) {
    if (!wsClient) return;
    wsClient.on('new_post', (post) => {
        const container = document.getElementById('posts-container');
        if (container && !document.getElementById('feed-view').classList.contains('hidden')) {
            addPostToFeed(post);
        }
    });
    wsClient.on('new_comment', (comment) => {
        const currentPostId = Store.getState().params.id;
        if (currentPostId === comment.post_id && !document.getElementById('post-detail-view').classList.contains('hidden')) {
            addCommentToView(comment);
        }
    });
    wsClient.on('post_reaction_update', (update) => {
        updatePostReactionUI(update.post_id, update.likes, update.dislikes);
    });
    wsClient.on('comment_reaction_update', (update) => {
        updateCommentReactionUI(update.comment_id, update.likes, update.dislikes);
    });
}

