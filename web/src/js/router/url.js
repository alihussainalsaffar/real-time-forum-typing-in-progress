/**
 * FILE: web/js/router/url.js
 * PURPOSE: Converts routes into URL paths.
 */

/**
 * FUNCTION: constructUrl
 * PURPOSE: Converts a route into a browser path.
 * INPUT: route name and params
 * OUTPUT: URL path string
 */
export function constructUrl(route, params) {
    if (route === 'login') return '/login';
    if (route === 'register') return '/register';
    if (route === 'feed') return '/';
    if (route === 'create-post') return '/create-post';
    if (route === 'post-detail' && params.id) return `/post/${params.id}`;
    if (route === '404') return '/404';
    return '/';
}
