// FILE: .\web\src\js\app\render.js
// PURPOSE: Render.

import { renderFeed, renderCreatePost, renderPostDetail } from '../forum/index.js';

// renderApp renders the correct view based on user and route state.
export function renderApp(state) {
    const { user, route } = state;
    const header = document.getElementById('main-header');
    const sidebar = document.getElementById('chat-sidebar');
    const onlineSidebar = document.getElementById('online-sidebar');
    const container = document.querySelector('.container');

    if (user) {
        header.classList.remove('hidden');
        if (route === '404' || route === '500') {
            sidebar.classList.add('hidden');
            onlineSidebar?.classList.add('hidden');
            container.classList.remove('app-grid');
            container.classList.add('auth-centered');
        } else {
            sidebar.classList.remove('hidden');
            onlineSidebar?.classList.remove('hidden');
            container.classList.add('app-grid');
            container.classList.remove('auth-centered');
        }
        document.getElementById('user-display').textContent = user.nickname || 'User';
        const navFeed = document.getElementById('nav-feed');
        const navCreate = document.getElementById('nav-create');
        if (navFeed) navFeed.classList.toggle('active', route === 'feed');
        if (navCreate) navCreate.classList.toggle('active', route === 'create-post');
    } else {
        header.classList.add('hidden');
        sidebar.classList.add('hidden');
        onlineSidebar?.classList.add('hidden');
        container.classList.remove('app-grid');
        container.classList.add('auth-centered');
    }

    ['login-view', 'register-view', 'feed-view', 'create-post-view', 'post-detail-view', 'not-found-view', 'error-500-view']
        .forEach(id => document.getElementById(id)?.classList.add('hidden'));

    if (route === 'login') document.getElementById('login-view').classList.remove('hidden');
    else if (route === 'register') document.getElementById('register-view').classList.remove('hidden');
    else if (route === 'feed') {
        document.getElementById('feed-view').classList.remove('hidden');
        renderFeed();
    } else if (route === 'create-post') {
        document.getElementById('create-post-view').classList.remove('hidden');
        renderCreatePost();
    } else if (route === 'post-detail') {
        document.getElementById('post-detail-view').classList.remove('hidden');
        renderPostDetail(state.params.id);
    } else if (route === '404') {
        document.getElementById('not-found-view')?.classList.remove('hidden');
    } else if (route === '500') {
        document.getElementById('error-500-view')?.classList.remove('hidden');
    }
}

