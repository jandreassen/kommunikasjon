// Disable SSR for admin pages to avoid hydration issues
// Admin pages load data client-side via API calls in onMount
export const ssr = false;
