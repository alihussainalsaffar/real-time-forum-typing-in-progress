/**
 * FILE: web/js/router/path.js
 * PURPOSE: Resolves the current path to a route and params.
 */

/**
 * FUNCTION: resolveRouteFromPath
 * PURPOSE: Maps URL paths to route names and extracts params.
 * INPUT: URL path string
 * OUTPUT: { route, params }
 */
export function resolveRouteFromPath(path) {
    let route = '404';
    let params = {};

    if (path === '/' || path === '') route = 'feed';
    else if (path === '/login') route = 'login';
    else if (path === '/register') route = 'register';
    else if (path === '/create-post') route = 'create-post';
    else if (path.startsWith('/post/')) {
        const id = path.split('/')[2];
        if (id) {
            route = 'post-detail';
            params = { id };
        }
    }

    return { route, params };
}
