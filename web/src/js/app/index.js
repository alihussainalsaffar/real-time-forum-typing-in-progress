/**
 * FILE: web/js/app/index.js
 * PURPOSE: Initializes the frontend application lifecycle.
 */

import { Store } from '../store/index.js';
import { Router } from '../router/index.js';
import { initAuth } from '../auth/index.js';
import { handleLogout } from '../auth/logout.js';
import { initSessionSync } from '../auth/session_sync.js';
import { initForum } from '../forum/index.js';
import { initChat } from '../chat.js';
import { initOnline } from '../online/index.js';
import { wsClient } from '../ws/index.js';
import { cleanupLaunchScreen } from './launch.js';
import { renderApp } from './render.js';

// initApp boots the app: runs auth check, initializes modules, and sets up render/WS.
export function initApp() {
    // This function runs automatically as soon as the HTML is loaded in the browser.
    document.addEventListener('DOMContentLoaded', () => {

        /**
         * 1. AUTHENTICATION CHECK
         * We ask the server: "Who am I?".
         * If the server sees a valid session cookie, it returns our user details.
         */
        fetch('/api/me')
            .then(async res => {
                if (res.ok) {
                    try {
                        const user = await res.json();
                        // Save the user in our global "Store" so all pages can access it.
                        Store.setState({ user });
                    } catch (e) {
                        console.error("Failed to parse user", e);
                    }
                }
            })
            .finally(() => {
                /**
                 * 2. ROUTING INITIALIZATION
                 * We start the router AFTER the auth check, so it knows whether
                 * to send us to the Feed page or the Login page.
                 */
                Router.init();
            });

        // 3. INITIALIZE SUB-MODULES
        // These link event listeners (like clicking "Submit") to the actual logic.
        initAuth();
        initForum(wsClient); // Pass the WebSocket client so forum actions can use it
        initChat();
        initOnline(wsClient);
        initSessionSync();

        // 3b. SESSION SYNC: Force-logout other tabs in real time.
        wsClient.on('session_logout', () => {
            if (Store.getState().user) {
                handleLogout();
            }
        });
        wsClient.on('session_refresh', async () => {
            try {
                const res = await fetch('/api/me');
                if (res.ok) {
                    const user = await res.json();
                    Store.setState({ user });
                    Router.navigateTo('feed');
                } else {
                    Store.setState({ user: null });
                    Router.navigateTo('login');
                }
            } catch (err) {
                console.error('Failed to refresh session', err);
            }
        });

        // 4. MANAGE WEBSOCKET CONNECTIONS BASED ON AUTH
        Store.subscribe((state) => {
            if (state.user) {
                if (!wsClient.isOpen()) {
                    wsClient.connect();
                }
            } else {
                wsClient.disconnect();
            }
        });

        // 5. OBSERVE STATE CHANGES
        // Every time the "Store" changes (e.g. user logs in, route changes),
        // run the renderApp function to update the screen.
        Store.subscribe(renderApp);

        // 6. INITIAL RENDER
        // Show the first page based on the current URL.
        renderApp(Store.getState());

        // 7. LAUNCH SCREEN CLEANUP
        // Fade out the loading screen after a short delay for a smooth experience.
        cleanupLaunchScreen();
    });
}
