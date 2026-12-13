import React, { useCallback, useEffect, useState } from 'react';
import { api } from '../api/client';
import { InlineSpinner, PageLoader } from '../components/Loader';

const ADMIN_TOKEN_KEY = 'dnyansons_admin_token';

const STATUS_FILTERS = [
  { value: 'all', label: 'All' },
  { value: 'new', label: 'New' },
  { value: 'in_review', label: 'In Review' },
  { value: 'contacted', label: 'Contacted' },
  { value: 'closed', label: 'Closed' },
];

const INQUIRY_STATUSES = STATUS_FILTERS.filter((item) => item.value !== 'all');

function formatUptime(totalSeconds) {
  const sec = Math.max(0, Number(totalSeconds) || 0);
  const days = Math.floor(sec / 86400);
  const hours = Math.floor((sec % 86400) / 3600);
  const mins = Math.floor((sec % 3600) / 60);
  const remSec = sec % 60;
  if (days > 0) return `${days}d ${hours}h ${mins}m`;
  if (hours > 0) return `${hours}h ${mins}m`;
  if (mins > 0) return `${mins}m ${remSec}s`;
  return `${remSec}s`;
}

function formatDate(isoStr) {
  if (!isoStr) return '—';
  const d = new Date(isoStr);
  if (Number.isNaN(d.getTime())) return String(isoStr);
  return d.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function formatNumber(n) {
  return (Number(n) || 0).toLocaleString();
}

function formatStatusLabel(status) {
  const match = INQUIRY_STATUSES.find((s) => s.value === status);
  return match ? match.label : status || 'New';
}

function buildMailtoHref(inq) {
  const subject = `Re: Your ${inq.service || 'Dnyansons'} Inquiry`;
  const body = `Hi ${inq.name || ''},\n\nThank you for reaching out to Dnyansons regarding ${inq.service || 'your project'}.\n\nBest regards,\nDnyansons Support\nsupport@dnyansons.com\n`;
  return `mailto:${inq.email}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
}

export default function AdminDashboard({ onNavigate }) {
  const [token, setToken] = useState(() => {
    try {
      return window.sessionStorage.getItem(ADMIN_TOKEN_KEY) || '';
    } catch {
      return '';
    }
  });
  const [tokenInput, setTokenInput] = useState('');
  const [showToken, setShowToken] = useState(false);

  const [authError, setAuthError] = useState('');
  const [loadingInitial, setLoadingInitial] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [actionError, setActionError] = useState('');

  const [activeTab, setActiveTab] = useState('overview');
  const [overview, setOverview] = useState(null);
  const [content, setContent] = useState(null);

  const [inquiries, setInquiries] = useState([]);
  const [inquiryCounts, setInquiryCounts] = useState({
    all: 0,
    new: 0,
    in_review: 0,
    contacted: 0,
    closed: 0,
  });
  const [statusFilter, setStatusFilter] = useState('all');
  const [searchDraft, setSearchDraft] = useState('');
  const [committedSearch, setCommittedSearch] = useState('');
  const [inquiriesLoading, setInquiriesLoading] = useState(false);
  const [updatingId, setUpdatingId] = useState(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState(null);
  const [deletingId, setDeletingId] = useState(null);

  const handleLockConsole = useCallback((notice = '') => {
    try {
      window.sessionStorage.removeItem(ADMIN_TOKEN_KEY);
    } catch {
      // Ignore storage failures
    }
    setToken('');
    setTokenInput('');
    setOverview(null);
    setContent(null);
    setInquiries([]);
    setActionError('');
    setAuthError(notice);
  }, []);

  const loadAllData = useCallback(
    async (activeToken, filterStatus, searchText, { silent = false } = {}) => {
      if (!activeToken) return false;
      if (silent) {
        setRefreshing(true);
      } else {
        setLoadingInitial(true);
      }
      setActionError('');
      try {
        const [ov, inqRes, cntRes] = await Promise.all([
          api.adminOverview(activeToken),
          api.adminListInquiries(activeToken, { status: filterStatus, q: searchText, limit: 100 }),
          api.adminContent(activeToken),
        ]);
        setOverview(ov);
        setInquiries(inqRes.inquiries || []);
        if (inqRes.counts) setInquiryCounts(inqRes.counts);
        setContent(cntRes);
        setAuthError('');
        return true;
      } catch (err) {
        if (err.status === 401) {
          handleLockConsole('Invalid or expired admin token. Please sign in again.');
        } else if (err.status === 503) {
          const msg = err.message || 'Admin Console is disabled until ADMIN_TOKEN is configured.';
          if (!overview) {
            handleLockConsole(msg);
          } else {
            setActionError(msg);
          }
        } else {
          const msg = err.message || 'Failed to load admin console data.';
          if (!overview) {
            setAuthError(msg);
          } else {
            setActionError(msg);
          }
        }
        return false;
      } finally {
        setLoadingInitial(false);
        setRefreshing(false);
      }
    },
    [handleLockConsole, overview]
  );

  useEffect(() => {
    if (!token) return;
    loadAllData(token, 'all', '', { silent: false });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  const fetchFilteredInquiries = useCallback(
    async (nextStatus, nextSearch) => {
      if (!token) return;
      setInquiriesLoading(true);
      setActionError('');
      try {
        const res = await api.adminListInquiries(token, {
          status: nextStatus,
          q: nextSearch,
          limit: 100,
        });
        setInquiries(res.inquiries || []);
        if (res.counts) setInquiryCounts(res.counts);
      } catch (err) {
        if (err.status === 401) {
          handleLockConsole('Session expired. Please authenticate again.');
        } else {
          setActionError(err.message || 'Could not filter inquiries.');
        }
      } finally {
        setInquiriesLoading(false);
      }
    },
    [token, handleLockConsole]
  );

  const handleLoginSubmit = async (e) => {
    e.preventDefault();
    const trimmed = tokenInput.trim();
    if (!trimmed) {
      setAuthError('Enter the server ADMIN_TOKEN to unlock the console.');
      return;
    }
    setAuthError('');
    setLoadingInitial(true);
    try {
      const [ov, inqRes, cntRes] = await Promise.all([
        api.adminOverview(trimmed),
        api.adminListInquiries(trimmed, { status: 'all', q: '', limit: 100 }),
        api.adminContent(trimmed),
      ]);
      try {
        window.sessionStorage.setItem(ADMIN_TOKEN_KEY, trimmed);
      } catch {
        // Ignore sessionStorage restrictions
      }
      setOverview(ov);
      setInquiries(inqRes.inquiries || []);
      if (inqRes.counts) setInquiryCounts(inqRes.counts);
      setContent(cntRes);
      setStatusFilter('all');
      setSearchDraft('');
      setCommittedSearch('');
      setToken(trimmed);
      setTokenInput('');
    } catch (err) {
      setAuthError(err.message || 'Authentication failed.');
    } finally {
      setLoadingInitial(false);
    }
  };

  const handleStatusChange = async (inquiryId, nextStatus) => {
    setUpdatingId(inquiryId);
    setActionError('');
    try {
      await api.adminUpdateInquiryStatus(token, inquiryId, nextStatus);
      await Promise.all([
        fetchFilteredInquiries(statusFilter, committedSearch),
        api.adminOverview(token).then(setOverview).catch(() => {}),
      ]);
    } catch (err) {
      if (err.status === 401) {
        handleLockConsole('Invalid or expired admin token.');
      } else {
        setActionError(err.message || 'Failed to update inquiry status.');
      }
    } finally {
      setUpdatingId(null);
    }
  };

  const handleDeleteInquiry = async (inquiryId) => {
    setDeletingId(inquiryId);
    setActionError('');
    try {
      await api.adminDeleteInquiry(token, inquiryId);
      setConfirmDeleteId(null);
      await Promise.all([
        fetchFilteredInquiries(statusFilter, committedSearch),
        api.adminOverview(token).then(setOverview).catch(() => {}),
      ]);
    } catch (err) {
      if (err.status === 401) {
        handleLockConsole('Invalid or expired admin token.');
      } else {
        setActionError(err.message || 'Failed to delete inquiry.');
      }
    } finally {
      setDeletingId(null);
    }
  };

  const handleSelectFilter = (nextStatus) => {
    setStatusFilter(nextStatus);
    setConfirmDeleteId(null);
    fetchFilteredInquiries(nextStatus, committedSearch);
  };

  const handleSearchSubmit = (e) => {
    e.preventDefault();
    const trimmed = searchDraft.trim();
    setCommittedSearch(trimmed);
    setConfirmDeleteId(null);
    fetchFilteredInquiries(statusFilter, trimmed);
  };

  const handleClearSearch = () => {
    setSearchDraft('');
    setCommittedSearch('');
    fetchFilteredInquiries(statusFilter, '');
  };

  // Unauthenticated gate
  if (!token) {
    return (
      <section className="admin-shell">
        <div className="admin-auth-wrap">
          <div className="admin-auth-card">
            <span className="admin-auth-badge">Protected Operations</span>
            <h1 style={{ margin: '0 0 8px', fontSize: '24px' }}>Admin Console</h1>
            <p style={{ margin: '0 0 18px', fontSize: '14px', color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Sign in with your server <code>ADMIN_TOKEN</code> to manage project inquiries, inspect live analytics,
              and monitor Dnyansons platform health. Your token is stored only for this browser tab session.
            </p>

            {authError && (
              <div className="admin-alert admin-alert-error" role="alert">
                {authError}
              </div>
            )}

            <form onSubmit={handleLoginSubmit}>
              <label
                htmlFor="admin-token-input"
                style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: 6 }}
              >
                Admin Token
              </label>
              <div className="admin-token-row">
                <input
                  id="admin-token-input"
                  type={showToken ? 'text' : 'password'}
                  className="input"
                  value={tokenInput}
                  onChange={(e) => setTokenInput(e.target.value)}
                  placeholder="Enter ADMIN_TOKEN..."
                  autoComplete="current-password"
                  disabled={loadingInitial}
                />
                <button
                  type="button"
                  className="btn btn-ghost"
                  onClick={() => setShowToken((prev) => !prev)}
                >
                  {showToken ? 'Hide' : 'Show'}
                </button>
              </div>

              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, marginTop: 16 }}>
                <button type="submit" className="btn btn-primary" disabled={loadingInitial}>
                  {loadingInitial && <InlineSpinner size={14} />}
                  {loadingInitial ? 'Verifying...' : 'Unlock Console'}
                </button>
                <button
                  type="button"
                  className="btn btn-ghost"
                  onClick={() => onNavigate({ page: 'home' })}
                >
                  Back to Site
                </button>
              </div>
            </form>
          </div>
        </div>
      </section>
    );
  }

  if (loadingInitial && !overview) {
    return (
      <section className="admin-shell">
        <div className="company-container">
          <PageLoader
            variant="cards"
            count={4}
            label="Loading Admin Console..."
            sublabel="Fetching inquiries, runtime diagnostics, and 30-day analytics"
          />
        </div>
      </section>
    );
  }

  const sys = overview?.system || {};
  const inqStats = overview?.inquiries || {};
  const plat = overview?.platform || {};
  const analytics = overview?.analytics || {};
  const dailyTraffic = analytics.daily_traffic || [];
  const maxDailyViews = Math.max(1, ...dailyTraffic.map((d) => Number(d.views) || 0));

  return (
    <section className="admin-shell">
      <div className="company-container">
        <div className="admin-header">
          <div>
            <h1 style={{ margin: '0 0 6px', fontSize: '26px', fontWeight: 800 }}>Dnyansons Admin Console</h1>
            <p style={{ margin: 0, fontSize: '13.5px', color: 'var(--text-muted)' }}>
              {sys.canonical_origin || 'dnyansons.com'} &middot; Updated {formatDate(sys.server_time)}
            </p>
          </div>

          <div className="admin-header-actions">
            <span className={`admin-health-pill ${sys.mysql_ok ? 'ok' : 'err'}`}>
              MySQL: {sys.mysql_ok ? 'Online' : 'Offline'}
            </span>
            <span className={`admin-health-pill ${sys.sandbox_db_ok ? 'ok' : 'warn'}`}>
              Sandbox: {sys.sandbox_db_ok ? (sys.sandbox_isolated ? 'Isolated RO' : 'Online (Shared DB User)') : 'Offline'}
            </span>
            <span className="admin-health-pill">Runner: {sys.code_runner_mode || 'disabled'}</span>
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              disabled={refreshing}
              onClick={() => loadAllData(token, statusFilter, committedSearch, { silent: true })}
            >
              {refreshing && <InlineSpinner size={13} />}
              {refreshing ? 'Refreshing...' : 'Refresh'}
            </button>
            <button type="button" className="btn btn-ghost btn-sm" onClick={() => handleLockConsole('')}>
              Lock Console
            </button>
          </div>
        </div>

        {actionError && (
          <div className="admin-alert admin-alert-error" role="alert">
            {actionError}
          </div>
        )}

        <div className="admin-tabs" role="tablist" aria-label="Admin sections">
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'overview'}
            className={`admin-tab ${activeTab === 'overview' ? 'active' : ''}`}
            onClick={() => setActiveTab('overview')}
          >
            Overview
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'inquiries'}
            className={`admin-tab ${activeTab === 'inquiries' ? 'active' : ''}`}
            onClick={() => setActiveTab('inquiries')}
          >
            Inquiries
            <span className="admin-tab-count">
              {inqStats.new ? `${inqStats.new} new` : formatNumber(inqStats.total)}
            </span>
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'content'}
            className={`admin-tab ${activeTab === 'content' ? 'active' : ''}`}
            onClick={() => setActiveTab('content')}
          >
            Content &amp; Tools
          </button>
        </div>

        {activeTab === 'overview' && (
          <div>
            <div className="admin-kpi-grid">
              <div className="admin-kpi-card">
                <div className="admin-kpi-label">Leads &amp; Inquiries</div>
                <div className="admin-kpi-value">{formatNumber(inqStats.total)}</div>
                <div className="admin-kpi-sub">
                  {formatNumber(inqStats.new)} new &middot; {formatNumber(inqStats.last_7d)} in last 7d
                </div>
              </div>

              <div className="admin-kpi-card">
                <div className="admin-kpi-label">30d Pageviews</div>
                <div className="admin-kpi-value">{formatNumber(analytics.pageviews_30d)}</div>
                <div className="admin-kpi-sub">
                  {formatNumber(analytics.unique_visitors)} visitors &middot; {formatNumber(analytics.events_30d)}{' '}
                  events
                </div>
              </div>

              <div className="admin-kpi-card">
                <div className="admin-kpi-label">Interview Solves</div>
                <div className="admin-kpi-value">{formatNumber(plat.solved_submissions)}</div>
                <div className="admin-kpi-sub">
                  {formatNumber(plat.active_learners)} learners &middot; {formatNumber(plat.total_questions)}{' '}
                  questions
                </div>
              </div>

              <div className="admin-kpi-card">
                <div className="admin-kpi-label">Saved Tool Snippets</div>
                <div className="admin-kpi-value">{formatNumber(plat.total_snippets)}</div>
                <div className="admin-kpi-sub">
                  {formatNumber(plat.total_study_guides)} guides &middot; {formatNumber(plat.total_comparisons)}{' '}
                  comparisons
                </div>
              </div>
            </div>

            <div className="admin-panel">
              <h2 className="admin-panel-title">
                <span>14-Day Daily Traffic (Pageviews)</span>
                <span style={{ fontSize: '12.5px', fontWeight: 500, color: 'var(--text-dim)' }}>
                  Last {dailyTraffic.length || 0} active days
                </span>
              </h2>
              {dailyTraffic.length === 0 ? (
                <p style={{ margin: 0, fontSize: '13.5px', color: 'var(--text-muted)' }}>
                  No pageview records collected in the last 14 days yet.
                </p>
              ) : (
                <div className="admin-chart-wrap">
                  <div className="admin-bars">
                    {dailyTraffic.map((pt) => {
                      const pct = Math.max(4, Math.round(((Number(pt.views) || 0) / maxDailyViews) * 100));
                      return (
                        <div key={pt.day} className="admin-bar-col" title={`${pt.day}: ${pt.views} views`}>
                          <span className="admin-bar-val">{pt.views}</span>
                          <div className="admin-bar-track">
                            <div className="admin-bar-fill" style={{ height: `${pct}%` }} />
                          </div>
                          <span className="admin-bar-day">{String(pt.day || '').slice(5)}</span>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>

            <div className="admin-two-col">
              <div className="admin-panel">
                <h2 className="admin-panel-title">Top Pages (30d)</h2>
                {(analytics.top_pages || []).length === 0 ? (
                  <p style={{ margin: 0, fontSize: '13.5px', color: 'var(--text-muted)' }}>No pageviews recorded.</p>
                ) : (
                  (analytics.top_pages || []).map((item) => (
                    <div key={item.path} className="admin-list-row">
                      <span className="admin-code-path">{item.path}</span>
                      <strong>{formatNumber(item.views)}</strong>
                    </div>
                  ))
                )}
              </div>

              <div className="admin-panel">
                <h2 className="admin-panel-title">Tracked Events (30d)</h2>
                {(analytics.events || []).length === 0 ? (
                  <p style={{ margin: 0, fontSize: '13.5px', color: 'var(--text-muted)' }}>No events recorded.</p>
                ) : (
                  (analytics.events || []).map((ev) => (
                    <div key={ev.event_type} className="admin-list-row">
                      <span className="admin-code-path">{ev.event_type}</span>
                      <strong>{formatNumber(ev.count)}</strong>
                    </div>
                  ))
                )}
              </div>
            </div>

            <div className="admin-panel">
              <h2 className="admin-panel-title">System &amp; Security Posture</h2>
              <div className="admin-sys-grid">
                <div className="admin-sys-item">
                  <div className="admin-sys-item-label">Primary Database</div>
                  <div className="admin-sys-item-val">{sys.mysql_ok ? 'MySQL Connected' : 'Disconnected'}</div>
                </div>
                <div className="admin-sys-item">
                  <div className="admin-sys-item-label">SQL Sandbox DB</div>
                  <div className="admin-sys-item-val">
                    {sys.sandbox_db_ok
                      ? sys.sandbox_isolated
                        ? 'Connected (Isolated RO User)'
                        : 'Connected (Warning: Shared User)'
                      : 'Disabled / Unset'}
                  </div>
                </div>
                <div className="admin-sys-item">
                  <div className="admin-sys-item-label">CODE_RUNNER_MODE</div>
                  <div className="admin-sys-item-val">{sys.code_runner_mode || 'disabled'}</div>
                </div>
                <div className="admin-sys-item">
                  <div className="admin-sys-item-label">TRUST_PROXY</div>
                  <div className="admin-sys-item-val">{sys.trust_proxy ? 'Enabled' : 'Disabled (Direct)'}</div>
                </div>
                <div className="admin-sys-item">
                  <div className="admin-sys-item-label">Process Uptime</div>
                  <div className="admin-sys-item-val">{formatUptime(sys.uptime_seconds)}</div>
                </div>
                <div className="admin-sys-item">
                  <div className="admin-sys-item-label">Support Contact</div>
                  <div className="admin-sys-item-val">support@dnyansons.com</div>
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'inquiries' && (
          <div>
            <div className="admin-toolbar">
              <div className="admin-filter-pills" role="group" aria-label="Filter inquiries by status">
                {STATUS_FILTERS.map((f) => {
                  const cnt = inquiryCounts[f.value] ?? 0;
                  return (
                    <button
                      key={f.value}
                      type="button"
                      className={`admin-filter-pill ${statusFilter === f.value ? 'active' : ''}`}
                      onClick={() => handleSelectFilter(f.value)}
                    >
                      {f.label} ({formatNumber(cnt)})
                    </button>
                  );
                })}
              </div>

              <form className="admin-search-form" onSubmit={handleSearchSubmit}>
                <input
                  type="search"
                  className="input"
                  value={searchDraft}
                  onChange={(e) => setSearchDraft(e.target.value)}
                  placeholder="Search name, email, company, service..."
                  aria-label="Search inquiries"
                />
                <button type="submit" className="btn btn-primary btn-sm">
                  Search
                </button>
                {committedSearch && (
                  <button type="button" className="btn btn-ghost btn-sm" onClick={handleClearSearch}>
                    Clear
                  </button>
                )}
              </form>
            </div>

            {inquiriesLoading && (
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 12, fontSize: 13.5 }}>
                <InlineSpinner size={14} /> Updating inquiries...
              </div>
            )}

            {inquiries.length === 0 ? (
              <div className="admin-panel">
                <p style={{ margin: 0, fontSize: '14px', color: 'var(--text-muted)' }}>
                  No inquiries match the current filter{committedSearch ? ` ("${committedSearch}")` : ''}.
                </p>
              </div>
            ) : (
              <div className="admin-inquiry-list">
                {inquiries.map((inq) => (
                  <article key={inq.id} className="admin-inquiry-card">
                    <div className="admin-inquiry-top">
                      <div>
                        <strong style={{ fontSize: '16px' }}>{inq.name}</strong>
                        {inq.company && (
                          <span style={{ color: 'var(--text-muted)', fontSize: '14px' }}> &middot; {inq.company}</span>
                        )}
                        <div style={{ fontSize: '12.5px', color: 'var(--text-dim)', marginTop: 2 }}>
                          #{inq.id} &middot; Received {formatDate(inq.created_at)}
                        </div>
                      </div>
                      <span className={`admin-status-badge admin-status-${inq.status || 'new'}`}>
                        {formatStatusLabel(inq.status)}
                      </span>
                    </div>

                    <div className="admin-inquiry-meta">
                      <a href={`mailto:${inq.email}`} className="admin-meta-chip">
                        {inq.email}
                      </a>
                      {inq.service && <span className="admin-meta-chip">Service: {inq.service}</span>}
                      {inq.tech_stack && <span className="admin-meta-chip">Stack: {inq.tech_stack}</span>}
                      {inq.budget && <span className="admin-meta-chip">Budget: {inq.budget}</span>}
                    </div>

                    <p className="admin-inquiry-msg">{inq.message}</p>

                    <div className="admin-inquiry-actions">
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                        <label htmlFor={`status-${inq.id}`} style={{ fontSize: '13px', color: 'var(--text-muted)' }}>
                          Status:
                        </label>
                        <select
                          id={`status-${inq.id}`}
                          className="input"
                          style={{ width: 'auto', minWidth: 140, padding: '6px 10px' }}
                          value={inq.status || 'new'}
                          disabled={updatingId === inq.id}
                          onChange={(e) => handleStatusChange(inq.id, e.target.value)}
                        >
                          {INQUIRY_STATUSES.map((s) => (
                            <option key={s.value} value={s.value}>
                              {s.label}
                            </option>
                          ))}
                        </select>
                        {updatingId === inq.id && <InlineSpinner size={14} />}
                      </div>

                      <div className="admin-inquiry-actions-right" style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                        <a href={buildMailtoHref(inq)} className="btn btn-ghost btn-sm">
                          Reply via Email
                        </a>

                        {confirmDeleteId === inq.id ? (
                          <>
                            <button
                              type="button"
                              className="btn btn-sm"
                              style={{
                                background: 'var(--rose)',
                                color: '#fff',
                                borderColor: 'var(--rose)',
                              }}
                              disabled={deletingId === inq.id}
                              onClick={() => handleDeleteInquiry(inq.id)}
                            >
                              {deletingId === inq.id && <InlineSpinner size={13} />}
                              {deletingId === inq.id ? 'Deleting...' : 'Confirm Delete'}
                            </button>
                            <button
                              type="button"
                              className="btn btn-ghost btn-sm"
                              disabled={deletingId === inq.id}
                              onClick={() => setConfirmDeleteId(null)}
                            >
                              Cancel
                            </button>
                          </>
                        ) : (
                          <button
                            type="button"
                            className="btn btn-ghost btn-sm"
                            style={{ color: 'var(--rose)' }}
                            onClick={() => setConfirmDeleteId(inq.id)}
                          >
                            Delete
                          </button>
                        )}
                      </div>
                    </div>
                  </article>
                ))}
              </div>
            )}
          </div>
        )}

        {activeTab === 'content' && (
          <div>
            <div className="admin-two-col">
              <div className="admin-panel">
                <h2 className="admin-panel-title">Interview Category Engagement</h2>
                {(content?.question_categories || []).length === 0 ? (
                  <p style={{ margin: 0, fontSize: '13.5px', color: 'var(--text-muted)' }}>No interview categories.</p>
                ) : (
                  (content?.question_categories || []).map((cat) => {
                    const totalQ = Math.max(1, Number(cat.total) || 0);
                    const pct = Math.min(100, Math.round(((Number(cat.solved) || 0) / totalQ) * 100));
                    return (
                      <div key={cat.category} style={{ marginBottom: 14 }}>
                        <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontSize: '13.5px' }}>
                          <button
                            type="button"
                            className="footer-link"
                            style={{ background: 'none', border: 0, padding: 0, fontWeight: 700, cursor: 'pointer' }}
                            onClick={() => onNavigate({ page: 'interview', category: cat.category })}
                          >
                            {cat.category}
                          </button>
                          <span style={{ color: 'var(--text-muted)', fontSize: '12.5px' }}>
                            {formatNumber(cat.total)} Qs &middot; {formatNumber(cat.solved)} solved &middot;{' '}
                            {formatNumber(cat.attempted)} attempted &middot; {formatNumber(cat.bookmarks)} saved
                          </span>
                        </div>
                        <div className="admin-progress-bar">
                          <div className="admin-progress-fill" style={{ width: `${pct}%` }} />
                        </div>
                      </div>
                    );
                  })
                )}
              </div>

              <div className="admin-panel">
                <h2 className="admin-panel-title">Saved Tool Snippets</h2>
                {(content?.tool_usage || []).length === 0 ? (
                  <p style={{ margin: 0, fontSize: '13.5px', color: 'var(--text-muted)' }}>
                    No saved tool snippets recorded yet.
                  </p>
                ) : (
                  (content?.tool_usage || []).map((item) => (
                    <div key={item.tool_slug} className="admin-list-row">
                      <span className="admin-code-path">{item.tool_slug}</span>
                      <strong>{formatNumber(item.snippets)} snippets</strong>
                    </div>
                  ))
                )}
              </div>
            </div>

            <div className="admin-two-col">
              <div className="admin-panel">
                <h2 className="admin-panel-title">
                  <span>Study Guides ({formatNumber((content?.study_guides || []).length)})</span>
                </h2>
                {(content?.study_guides || []).map((guide) => (
                  <div key={guide.id} className="admin-list-row">
                    <div>
                      <button
                        type="button"
                        className="footer-link"
                        style={{
                          background: 'none',
                          border: 0,
                          padding: 0,
                          textAlign: 'left',
                          fontWeight: 600,
                          cursor: 'pointer',
                        }}
                        onClick={() => onNavigate({ page: 'study-detail', slug: guide.slug })}
                      >
                        {guide.title}
                      </button>
                      <div style={{ fontSize: '12px', color: 'var(--text-dim)' }}>
                        {guide.stack} &middot; {guide.level}
                      </div>
                    </div>
                    <span className="admin-meta-chip">{guide.read_minutes} min</span>
                  </div>
                ))}
              </div>

              <div className="admin-panel">
                <h2 className="admin-panel-title">
                  <span>Tech Comparisons ({formatNumber((content?.comparisons || []).length)})</span>
                </h2>
                {(content?.comparisons || []).map((cmp) => (
                  <div key={cmp.id} className="admin-list-row">
                    <div>
                      <button
                        type="button"
                        className="footer-link"
                        style={{
                          background: 'none',
                          border: 0,
                          padding: 0,
                          textAlign: 'left',
                          fontWeight: 600,
                          cursor: 'pointer',
                        }}
                        onClick={() => onNavigate({ page: 'comparison', slug: cmp.slug })}
                      >
                        {cmp.title}
                      </button>
                      <div style={{ fontSize: '12px', color: 'var(--text-dim)' }}>
                        {cmp.category}: {cmp.left_name} vs {cmp.right_name}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}
      </div>
    </section>
  );
}
