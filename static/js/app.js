// =============================================
// Swim Taxi — Frontend JavaScript
// Shared utilities used across all pages
// =============================================

/**
 * Escape HTML special characters to prevent XSS
 */
function escapeHTML(str) {
  if (!str) return '';
  return str
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;');
}

/**
 * Fetch the current logged-in user.
 * Returns user object or null if not authenticated.
 */
async function fetchCurrentUser() {
  try {
    const res = await fetch('/api/me');
    if (res.status === 401) {
      window.location.href = '/index.html';
      return null;
    }
    if (!res.ok) return null;
    return await res.json();
  } catch (err) {
    console.error('fetchCurrentUser error:', err);
    return null;
  }
}

/**
 * Require authentication — redirect to login if not authenticated.
 * Call at the top of any protected page's script.
 */
function requireAuth() {
  // The actual check is done via fetchCurrentUser() inside init()
  // This function exists as a hook for future enhancements
}

/**
 * Check auth and redirect to `dest` if already logged in.
 * Use on login/register pages.
 */
async function checkAuthRedirect(dest) {
  try {
    const res = await fetch('/api/me');
    if (res.ok) {
      window.location.href = dest;
    }
  } catch {}
}

/**
 * Logout the current user.
 */
async function logout() {
  try {
    await fetch('/api/logout', { method: 'POST' });
  } catch {}
  window.location.href = '/index.html';
}
