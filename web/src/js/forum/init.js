// FILE: .\web\src\js\forum\init.js
// PURPOSE: Forum: Init.

import { initForumUI } from './init_ui.js';
import { initForumWS } from './init_ws.js';

// initForum initializes forum UI, data loaders, and WS hooks.
export function initForum(wsClient) {
    initForumUI();
    initForumWS(wsClient);
}

