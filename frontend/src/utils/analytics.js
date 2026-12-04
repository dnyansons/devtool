import { api } from '../api/client';

let lastTrackedPath = '';
let gaInitialized = false;

function ensureGtag() {
  if (typeof window === 'undefined' || typeof document === 'undefined') return null;
  const gaMeta = document.querySelector('meta[name="ga-measurement-id"]');
  const gaId = gaMeta ? gaMeta.getAttribute('content') : '';
  if (!gaId) return null;

  if (!gaInitialized) {
    gaInitialized = true;
    window.dataLayer = window.dataLayer || [];
    window.gtag = function gtag() {
      window.dataLayer.push(arguments);
    };
    window.gtag('js', new Date());
    window.gtag('config', gaId, { send_page_view: false });
  }
  return gaId;
}

export function trackPageView(pathname, title) {
  const path = pathname || '/';
  if (path === lastTrackedPath) return;
  lastTrackedPath = path;

  const gaId = ensureGtag();
  if (gaId && typeof window.gtag === 'function') {
    window.gtag('event', 'page_view', {
      page_title: title || document.title,
      page_location: window.location.href,
      page_path: path,
    });
  }

  api.trackAnalyticsEvent({
    event_type: 'pageview',
    path,
    title: title || document.title || '',
    referrer: document.referrer || '',
    meta: {
      vw: typeof window !== 'undefined' ? window.innerWidth : 0,
    },
  });
}

export function trackAnalyticsEvent(eventType, meta = {}) {
  const gaId = ensureGtag();
  if (gaId && typeof window.gtag === 'function') {
    window.gtag('event', eventType, meta);
  }
  api.trackAnalyticsEvent({
    event_type: eventType,
    path: typeof window !== 'undefined' ? window.location.pathname : '/',
    title: typeof document !== 'undefined' ? document.title : '',
    meta,
  });
}
