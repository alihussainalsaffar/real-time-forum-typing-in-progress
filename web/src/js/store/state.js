/**
 * FILE: web/js/store/state.js
 * PURPOSE: Initial application state.
 */

export const initialState = {
    user: null,         // Info about the logged-in user
    route: null,        // Which page we are currently on
    params: {},         // Extra data needed for the route (like post ID)
    posts: [],          // List of posts shown on the feed
    currentPost: null,  // Details of the post currently being viewed
    categories: []      // List of available forum categories
};
