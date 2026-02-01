/**
 * FILE: web/js/store/store.js
 * PURPOSE: The central store implementation.
 */

import { initialState } from './state.js';

// createStore creates the state store with get/set/subscribe helpers.
export function createStore() {
    return {
        state: { ...initialState },
        subscribers: [],

        getState() {
            return this.state;
        },

        /**
         * FUNCTION: setState
         * PURPOSE: Updates the memory and automatically tells everyone about the change.
         */
        setState(newState) {
            this.state = { ...this.state, ...newState };
            this.notify();
        },

        /**
         * FUNCTION: subscribe
         * PURPOSE: Allows a function to "sign up" for updates.
         */
        subscribe(callback) {
            this.subscribers.push(callback);
        },

        /**
         * FUNCTION: notify
         * PURPOSE: Runs every function in the subscribers list.
         */
        notify() {
            this.subscribers.forEach(cb => cb(this.state));
        },

        // Helper helper to quickly check if someone is logged in
        isLoggedIn() {
            return !!this.state.user;
        }
    };
}
