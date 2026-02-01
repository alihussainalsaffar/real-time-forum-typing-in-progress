/**
 * FILE: web/js/app/launch.js
 * PURPOSE: Handles launch screen cleanup timing.
 */

export function cleanupLaunchScreen() {
    setTimeout(() => {
        const launchScreen = document.getElementById('launch-screen');
        if (launchScreen) {
            launchScreen.classList.add('fade-out');
            setTimeout(() => launchScreen.remove(), 800);
        }
    }, 1000);
}
