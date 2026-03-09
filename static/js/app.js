// =============================================
// Swim Taxi — Frontend JavaScript
// Gemeinsame Hilfsfunktionen für alle Seiten
// =============================================

/**
 * HTML-Sonderzeichen escapen (XSS-Schutz)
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
 * Aktuell angemeldeten Benutzer abrufen.
 * Gibt Benutzerobjekt oder null zurück, wenn nicht angemeldet.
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
    console.error('fetchCurrentUser Fehler:', err);
    return null;
  }
}

/**
 * Authentifizierung erforderlich — weiterleiten zur Anmeldeseite, falls nicht angemeldet.
 * Am Anfang jeder geschützten Seite aufrufen.
 */
function requireAuth() {
  // Die eigentliche Prüfung erfolgt via fetchCurrentUser() in init()
}

/**
 * Authentifizierung prüfen und zu `dest` weiterleiten, falls bereits angemeldet.
 * Auf Login-/Registrierungsseiten verwenden.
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
 * Aktuellen Benutzer abmelden.
 */
async function logout() {
  try {
    await fetch('/api/logout', { method: 'POST' });
  } catch {}
  window.location.href = '/index.html';
}
