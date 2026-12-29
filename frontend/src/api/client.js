const SESSION_STORAGE_KEY = 'Dnyansons_session_key';

function generateSessionKey() {
  if (typeof window !== 'undefined' && window.crypto) {
    if (typeof window.crypto.randomUUID === 'function') {
      return 'ws-' + window.crypto.randomUUID();
    }
    if (typeof window.crypto.getRandomValues === 'function') {
      const bytes = new Uint8Array(16);
      window.crypto.getRandomValues(bytes);
      return 'ws-' + Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
    }
  }
  return 'ws-' + Math.random().toString(36).slice(2, 10);
}

export function getSessionKey() {
  let key = localStorage.getItem(SESSION_STORAGE_KEY);
  if (!key) {
    key = generateSessionKey();
    localStorage.setItem(SESSION_STORAGE_KEY, key);
  }
  return key;
}

async function request(path, options = {}) {
  const { timeoutMs = 12000, ...fetchOpts } = options;
  const controller = typeof AbortController !== 'undefined' && timeoutMs > 0 ? new AbortController() : null;
  const timerId = controller ? setTimeout(() => controller.abort(), timeoutMs) : null;
  const headers = {
    'Content-Type': 'application/json',
    'X-Session-Key': getSessionKey(),
    ...(fetchOpts.headers || {}),
  };
  try {
    const res = await fetch(path, {
      ...fetchOpts,
      headers,
      signal: fetchOpts.signal || controller?.signal,
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      const err = new Error(data.error || `Request failed (${res.status})`);
      err.status = res.status;
      throw err;
    }
    return data;
  } finally {
    if (timerId) clearTimeout(timerId);
  }
}

export const api = {
  health: (opts) => request('/api/health', opts),

  // Developer Tools
  jsonTool: (payload) => request('/api/tools/json', { method: 'POST', body: JSON.stringify(payload) }),
  base64Tool: (payload) => request('/api/tools/base64', { method: 'POST', body: JSON.stringify(payload) }),
  jwtTool: (payload) => request('/api/tools/jwt', { method: 'POST', body: JSON.stringify(payload) }),
  sqlTool: (payload) => request('/api/tools/sql', { method: 'POST', body: JSON.stringify(payload) }),
  urlTool: (payload) => request('/api/tools/url', { method: 'POST', body: JSON.stringify(payload) }),
  cronTool: (payload) => request('/api/tools/cron', { method: 'POST', body: JSON.stringify(payload) }),
  regexTool: (payload) => request('/api/tools/regex', { method: 'POST', body: JSON.stringify(payload) }),

  // Saved Tool Snippets (MySQL)
  listSnippets: (toolSlug) =>
    request(`/api/snippets${toolSlug ? `?tool_slug=${encodeURIComponent(toolSlug)}` : ''}`),
  createSnippet: (payload) => request('/api/snippets', { method: 'POST', body: JSON.stringify(payload) }),
  deleteSnippet: (id) => request(`/api/snippets/${id}`, { method: 'DELETE' }),

  // Interview Platform
  stats: (opts) => request('/api/stats', opts),
  listQuestions: (params = {}, opts) => {
    const sp = new URLSearchParams();
    if (!params.fields) {
      sp.set('fields', 'summary');
    }
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '' && v !== 'all') {
        sp.set(k, String(v));
      }
    });
    const qs = sp.toString();
    return request(`/api/questions${qs ? `?${qs}` : ''}`, opts);
  },
  getQuestion: (slug) => request(`/api/questions/${encodeURIComponent(slug)}`),
  saveProgress: (id, payload) =>
    request(`/api/questions/${id}/progress`, { method: 'POST', body: JSON.stringify(payload) }),
  runQuestion: (id, payload) =>
    request(`/api/questions/${id}/run`, { method: 'POST', body: JSON.stringify(payload) }),

  // AI Tools
  explainCode: (payload) => request('/api/ai/explain-code', { method: 'POST', body: JSON.stringify(payload) }),
  sqlGenerator: (payload) => request('/api/ai/sql-generator', { method: 'POST', body: JSON.stringify(payload) }),
  sqlOptimizer: (payload) => request('/api/ai/sql-optimizer', { method: 'POST', body: JSON.stringify(payload) }),
  sqlRun: (payload) => request('/api/ai/sql-run', { method: 'POST', body: JSON.stringify(payload) }),

  // Comparisons
  listComparisons: (params = {}, opts) => {
    const sp = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '' && v !== 'all') {
        sp.set(k, String(v));
      }
    });
    const qs = sp.toString();
    return request(`/api/comparisons${qs ? `?${qs}` : ''}`, opts);
  },
  getComparison: (slug) => request(`/api/comparisons/${encodeURIComponent(slug)}`),

  // Study Guides
  listStudyGuides: (params = {}, opts) => {
    const sp = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '' && v !== 'all') {
        sp.set(k, String(v));
      }
    });
    const qs = sp.toString();
    return request(`/api/study${qs ? `?${qs}` : ''}`, opts);
  },
  getStudyGuide: (slug) => request(`/api/study/${encodeURIComponent(slug)}`),

  // Company Contact Inquiry
  submitContact: (payload) =>
    request('/api/contact', { method: 'POST', body: JSON.stringify(payload) }),

  // Company & Engineering Assistant Chatbot
  sendChat: (payload) =>
    request('/api/chat', { method: 'POST', body: JSON.stringify(payload) }),

  // First-Party Analytics
  trackAnalyticsEvent: (payload) => {
    try {
      fetch('/api/analytics/event', {
        method: 'POST',
        keepalive: true,
        headers: {
          'Content-Type': 'application/json',
          'X-Session-Key': getSessionKey(),
        },
        body: JSON.stringify(payload),
      }).catch(() => {});
    } catch {
      // ignore analytics transport errors
    }
  },
};

async function adminRequest(path, token, options = {}) {
  return request(path, {
    ...options,
    headers: {
      ...(options.headers || {}),
      'X-Admin-Token': token || '',
    },
  });
}

api.adminOverview = (token) => adminRequest('/api/admin/overview', token);
api.adminListInquiries = (token, { status = 'all', q = '', limit = 100 } = {}) => {
  const params = new URLSearchParams();
  if (status && status !== 'all') params.set('status', status);
  if (q && q.trim()) params.set('search', q.trim());
  if (limit) params.set('limit', String(limit));
  const qs = params.toString();
  return adminRequest(`/api/admin/inquiries${qs ? `?${qs}` : ''}`, token);
};
api.adminUpdateInquiryStatus = (token, id, status) =>
  adminRequest(`/api/admin/inquiries/${id}`, token, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
api.adminDeleteInquiry = (token, id) =>
  adminRequest(`/api/admin/inquiries/${id}`, token, {
    method: 'DELETE',
  });
api.adminContent = (token) => adminRequest('/api/admin/content', token);

