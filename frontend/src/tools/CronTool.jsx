import React, { useEffect, useState } from 'react';
import { Clock, Calendar, Copy, Check, AlertTriangle } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

const PRESETS = [
  { label: 'Every Minute', expr: '* * * * *' },
  { label: 'Every 5 Min', expr: '*/5 * * * *' },
  { label: 'Hourly', expr: '0 * * * *' },
  { label: 'Daily Midnight', expr: '0 0 * * *' },
  { label: 'Weekdays 9 AM', expr: '0 9 * * MON-FRI' },
  { label: '1st of Month', expr: '0 0 1 * *' },
];

export default function CronTool() {
  const [expr, setExpr] = useState('*/15 9-17 * * MON-FRI');
  const [res, setRes] = useState(null);
  const [copied, setCopied] = useState(false);

  const fields = expr.trim().split(/\s+/);
  const f = [fields[0] || '*', fields[1] || '*', fields[2] || '*', fields[3] || '*', fields[4] || '*'];

  const updateField = (idx, val) => {
    const next = [...f];
    next[idx] = val || '*';
    setExpr(next.join(' '));
  };

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await api.cronTool({ expression: expr, count: 10 });
        setRes(data);
      } catch (e) {
        setRes({ valid: false, error: e.message });
      }
    }, 120);
    return () => clearTimeout(t);
  }, [expr]);

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 10 }}>
            <Clock size={22} color="#ec4899" /> Cron Expression Generator
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Build 5-field cron schedules visually, translate to plain English, and preview next 10 run timestamps.
          </div>
        </div>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => {
            navigator.clipboard?.writeText(expr);
            setCopied(true);
            setTimeout(() => setCopied(false), 1400);
          }}
        >
          {copied ? <Check size={14} color="var(--green)" /> : <Copy size={14} />}
          <span>{copied ? 'Copied' : 'Copy Cron'}</span>
        </button>
      </div>

      <div className="card-flat" style={{ marginBottom: 16 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 14 }}>
          {PRESETS.map((p) => (
            <button
              key={p.label}
              type="button"
              className={`btn btn-sm ${expr.trim() === p.expr ? 'btn-primary' : ''}`}
              onClick={() => setExpr(p.expr)}
            >
              {p.label}
            </button>
          ))}
        </div>

        <input
          className="input mono"
          style={{ fontSize: 'clamp(16px, 4vw, 22px)', fontWeight: 700, textAlign: 'center', letterSpacing: '0.06em', padding: '12px' }}
          value={expr}
          onChange={(e) => setExpr(e.target.value)}
        />

        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))',
            gap: 10,
            marginTop: 14,
          }}
        >
          {[
            { label: 'Minute (0-59)', idx: 0, options: ['*', '0', '*/5', '*/15', '*/30', '0,30'] },
            { label: 'Hour (0-23)', idx: 1, options: ['*', '0', '9', '9-17', '*/2', '*/6'] },
            { label: 'Day of Month (1-31)', idx: 2, options: ['*', '1', '15', '1,15', '*/2'] },
            { label: 'Month (1-12)', idx: 3, options: ['*', '1', '6', '1-6', 'JAN,JUL'] },
            { label: 'Day of Week (0-6)', idx: 4, options: ['*', 'MON-FRI', 'SAT,SUN', 'MON', '0'] },
          ].map((col) => (
            <div key={col.label} className="card-flat" style={{ padding: 10, background: 'var(--bg-subtle)' }}>
              <div style={{ fontSize: 11, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 6 }}>
                {col.label}
              </div>
              <input
                className="input mono"
                value={f[col.idx]}
                onChange={(e) => updateField(col.idx, e.target.value)}
              />
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4, marginTop: 6 }}>
                {col.options.map((opt) => (
                  <button
                    key={opt}
                    type="button"
                    className="btn btn-sm btn-ghost"
                    style={{ padding: '2px 6px', fontSize: 11 }}
                    onClick={() => updateField(col.idx, opt)}
                  >
                    {opt}
                  </button>
                ))}
              </div>
            </div>
          ))}
        </div>
      </div>

      {res && !res.valid && (
        <div className="alert alert-err" style={{ marginBottom: 16 }}>
          <AlertTriangle size={16} />
          <span>{res.error}</span>
        </div>
      )}

      {res?.valid && (
        <div className="split-2">
          <div className="card-flat">
            <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 8 }}>
              HUMAN READABLE SCHEDULE
            </div>
            <div style={{ fontSize: 19, fontWeight: 700, color: 'var(--accent-hover)', marginBottom: 12 }}>
              {res.description}
            </div>
            <div className="alert alert-info" style={{ fontSize: 12 }}>
              Supports standard 5-field syntax (`*`, `*/step`, `a-b`, `a,b`), named weekdays (`MON-FRI`), named months (`JAN-DEC`), and macros (`@daily`, `@hourly`, `@weekly`).
            </div>
          </div>

          <div className="card-flat">
            <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 8, display: 'flex', alignItems: 'center', gap: 6 }}>
              <Calendar size={14} /> NEXT 10 SCHEDULED RUNS
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {(res.next_runs || []).map((run, i) => (
                <div
                  key={i}
                  className="mono"
                  style={{
                    fontSize: 12.5,
                    padding: '6px 10px',
                    background: 'var(--bg-subtle)',
                    borderRadius: 7,
                    display: 'flex',
                    justifyContent: 'space-between',
                  }}
                >
                  <span style={{ color: 'var(--text-dim)' }}>#{i + 1}</span>
                  <span>{run}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      <SnippetBar toolSlug="cron" currentInput={expr} onLoad={(txt) => setExpr(txt)} />
    </div>
  );
}
