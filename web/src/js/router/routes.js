/**
 * FILE: web/js/router/routes.js
 * PURPOSE: Defines route configuration.
 */

/**
 * VALUE: routes
 * PURPOSE: Defines route auth requirements and titles.
 * INPUT: none
 * OUTPUT: route configuration map
 */
export const routes = {
    'login': { protected: false, title: 'Login' },
    'register': { protected: false, title: 'Register' },
    'feed': { protected: true, title: 'Forum Feed' },
    'create-post': { protected: true, title: 'Create Post' },
    'post-detail': { protected: true, title: 'Post Detail' },
    '404': { protected: false, title: 'Not Found' },
    '500': { protected: false, title: 'Server Error' }
};
