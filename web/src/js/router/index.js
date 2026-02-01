// FILE: .\web\src\js\router\index.js
// PURPOSE: Router: Index.

import { Store } from '../store/index.js';
import { routes } from './routes.js';
import { resolveRouteFromPath } from './path.js';
import { constructUrl } from './url.js';

export const Router = {
    /**
     * FUNCTION: init
     * PURPOSE: Sets up back/forward handling and performs initial route resolution.
     * INPUT: none
     * OUTPUT: none
     */
    init() {
        window.addEventListener('popstate', (e) => {
            if (e.state && e.state.route) {
                this.navigateTo(e.state.route, e.state.params, false);
            } else {
                this.handleInitialLoad();
            }
        });
        this.handleInitialLoad();
    },
    /**
     * FUNCTION: handleInitialLoad
     * PURPOSE: Reads the current URL path, resolves it to a route, then navigates without pushing history.
     * INPUT: none
     * OUTPUT: none
     */
    handleInitialLoad() {
        const path = window.location.pathname;
        const { route, params } = resolveRouteFromPath(path);
        this.navigateTo(route, params, false);
    },
    /**
     * FUNCTION: navigateTo
     * PURPOSE: Validates route, enforces auth rules, updates state/title, and optionally updates browser history.
     * INPUT: route name, optional params, optional pushState
     * OUTPUT: none
     */
    navigateTo(route, params = {}, pushState = true) {
        if (!routes[route]) route = '404';
        const routeConfig = routes[route];
        if (routeConfig.protected && !Store.isLoggedIn()) {
            this.navigateTo('login', {}, false);
            return;
        }
        if (!routeConfig.protected && Store.isLoggedIn() && (route === 'login' || route === 'register')) {
            this.navigateTo('feed', {}, false);
            return;
        }
        Store.setState({ route, params });
        document.title = `Real-Time Forum - ${routeConfig.title}`;
        if (pushState) {
            const url = constructUrl(route, params);
            window.history.pushState({ route, params }, routeConfig.title, url);
        }
    }
};

