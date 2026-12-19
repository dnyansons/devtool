import React, { useEffect, useState } from 'react';
import { Gauge, Sparkles, Play, Copy, Check, Settings2, AlertTriangle, CheckCircle2, Info } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';
import { InlineSpinner } from '../components/Loader';

const DEFAULT_SCHEMA = `CREATE TABLE departments (
  id INT PRIMARY KEY,
  name VARCHAR(80) NOT NULL
);

CREATE TABLE employees (
  id INT PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  department_id INT NOT NULL,
  salary INT NOT NULL,
  manager_id INT NULL,
  hired_at DATE NOT NULL
);

CREATE TABLE customers (
  id INT PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  email VARCHAR(120) NOT NULL,
  tier VARCHAR(20) NOT NULL
);

CREATE TABLE orders (
  id INT PRIMARY KEY,
  customer_id INT NOT NULL,
  amount DECIMAL(10,2) NOT NULL,
  status VARCHAR(20) NOT NULL,
  created_at DATE NOT NULL
);`;

const QUERY_PRESETS = [
  {
    label: 'Non-Sargable YEAR() + SELECT *',
    sql: `SELECT * FROM orders WHERE status = 'paid' AND YEAR(created_at) = 2026 ORDER BY created_at DESC;`,
  },
  {
    label: 'NOT IN NULL Trap',
    sql: `SELECT * FROM customers WHERE id NOT IN (SELECT customer_id FROM orders WHERE status = 'paid');`,
  },
  {
    label: 'Leading LIKE % + Deep OFFSET',
    sql: `SELECT * FROM employees WHERE name LIKE '%an%' ORDER BY salary DESC LIMIT 10 OFFSET 500;`,
  },
  {
    label: 'OR Filter Across Columns',
    sql: `SELECT * FROM orders WHERE customer_id = 1 OR status = 'pending' ORDER BY amount DESC;`,
  },
];

function severityBadge(sev) {
  if (sev === 'high') {
    return { bg: 'var(--rose-soft)', color: 'var(--rose)', label: 'HIGH IMPACT', Icon: AlertTriangle };
  }
  if (sev === 'medium') {
    return { bg: 'var(--amber-soft)', color: 'var(--amber)', label: 'MEDIUM', Icon: AlertTriangle };
  }
  return { bg: 'var(--green-soft)', color: 'var(--green)', label: 'GOOD', Icon: CheckCircle2 };
}

export default function SqlOptimizerTool() {
  const [sql, setSql] = useState(QUERY_PRESETS[0].sql);
  const [schemaSQL, setSchemaSQL] = useState(DEFAULT_SCHEMA);
  const [dialect, setDialect] = useState('mysql');
  const [showSchema, setShowSchema] = useState(false);
  const [showLLM, setShowLLM] = useState(false);
  const [apiKey, setApiKey] = useState('');
  const [res, setRes] = useState(null);
  const [explainRes, setExplainRes] = useState(null);
  const [analyzing, setAnalyzing] = useState(false);
  const [explaining, setExplaining] = useState(false);
  const [errMsg, setErrMsg] = useState('');
  const [copiedKey, setCopiedKey] = useState('');

  const analyze = async (nextSQL = sql) => {
    if (!nextSQL.trim()) return;
    setAnalyzing(true);
    setErrMsg('');
    setExplainRes(null);
    try {
      const data = await api.sqlOptimizer({
        sql: nextSQL,
        schema_sql: schemaSQL,
        dialect,
        api_key: apiKey,
      });
      setRes(data);
    } catch (e) {
      setErrMsg(e.message || 'Optimization analysis failed.');
    } finally {
      setAnalyzing(false);
    }
  };

  useEffect(() => {
    analyze().catch(() => {});
  }, []);

  const runLiveExplain = async (targetSQL) => {
    if (!targetSQL) return;
    const stripped = targetSQL.trim().replace(/^EXPLAIN\s+/i, '');
    setExplaining(true);
    try {
      const data = await api.sqlRun({ sql: `EXPLAIN ${stripped}` });
      setExplainRes(data);
    } catch (e) {
      setExplainRes({ error: e.message || 'EXPLAIN execution failed.' });
    } finally {
      setExplaining(false);
    }
  };

  const copyText = (tag, txt) => {
    if (!txt) return;
    navigator.clipboard?.writeText(txt).catch(() => {});
    setCopiedKey(tag);
    setTimeout(() => setCopiedKey(''), 1400);
  };

  const scoreColor =
    (res?.score ?? 100) >= 85 ? 'var(--green)' : (res?.score ?? 100) >= 65 ? 'var(--amber)' : 'var(--rose)';

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Gauge size={18} color="#10b981" /> AI SQL Optimizer &amp; Index Advisor
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Detect non-sargable filters, NULL traps, and deep OFFSETs—get safe SQL rewrites, composite CREATE INDEX DDL, and live MySQL EXPLAIN output.
          </div>
        </div>

        <div className="toolbar-group">
          <select className="select" style={{ width: 130 }} value={dialect} onChange={(e) => setDialect(e.target.value)}>
            <option value="mysql">MySQL 8</option>
            <option value="postgresql">PostgreSQL</option>
          </select>
          <button
            type="button"
            className={`btn btn-sm ${showSchema ? 'btn-primary' : ''}`}
            onClick={() => setShowSchema((v) => !v)}
          >
            {showSchema ? 'Hide Schema DDL' : 'Edit Schema DDL'}
          </button>
          <button type="button" className="btn btn-sm" onClick={() => setShowLLM((v) => !v)}>
            <Settings2 size={14} /> LLM Key
          </button>
        </div>
      </div>

      {showLLM && (
        <div className="card-flat" style={{ marginBottom: 14 }}>
          <input
            className="input mono"
            type="password"
            placeholder="Optional OpenAI API Key (defaults to built-in SQL & Leftmost-Prefix Index Advisor)"
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
          />
        </div>
      )}

      <div className="card-flat" style={{ marginBottom: 16 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 12 }}>
          {QUERY_PRESETS.map((p) => (
            <button
              key={p.label}
              type="button"
              className={`btn btn-sm ${sql === p.sql ? 'btn-primary' : ''}`}
              onClick={() => {
                setSql(p.sql);
                analyze(p.sql);
              }}
            >
              {p.label}
            </button>
          ))}
        </div>

        <textarea
          className="textarea mono"
          style={{ minHeight: 110, marginBottom: 10 }}
          value={sql}
          onChange={(e) => setSql(e.target.value)}
          placeholder="Paste a slow SELECT, WITH, UPDATE, or DELETE query..."
          spellCheck={false}
        />

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
          <button type="button" className="btn btn-primary" disabled={analyzing} onClick={() => analyze()}>
            {analyzing ? <InlineSpinner size={15} /> : <Sparkles size={15} />}
            {analyzing ? 'Analyzing...' : 'Analyze & Optimize SQL'}
          </button>
        </div>
      </div>

      {showSchema && (
        <div className="card-flat" style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 13, fontWeight: 700, marginBottom: 8 }}>Schema Context (DDL)</div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 190 }}
            value={schemaSQL}
            onChange={(e) => setSchemaSQL(e.target.value)}
            spellCheck={false}
          />
        </div>
      )}

      {errMsg && (
        <div className="alert alert-err" style={{ marginBottom: 16 }}>
          {errMsg}
        </div>
      )}

      {res && (
        <>
          {/* Score & Diagnostics Summary */}
          <div className="card-flat" style={{ marginBottom: 16 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12, marginBottom: 12 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                <div
                  style={{
                    padding: '8px 14px',
                    borderRadius: 12,
                    background: 'var(--bg-subtle)',
                    border: '1px solid var(--border)',
                    textAlign: 'center',
                  }}
                >
                  <div style={{ fontSize: 10.5, fontWeight: 700, color: 'var(--text-dim)' }}>HEALTH SCORE</div>
                  <div style={{ fontSize: 22, fontWeight: 800, color: scoreColor }}>{res.score}/100</div>
                </div>
                <div>
                  <strong style={{ fontSize: 14.5, display: 'block', marginBottom: 2 }}>Query Diagnostic Findings</strong>
                  <div style={{ fontSize: 13, color: 'var(--text-muted)' }}>{res.summary}</div>
                </div>
              </div>
              <span className="badge badge-accent">{res.mode}</span>
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {(res.issues || []).map((iss, idx) => {
                const badge = severityBadge(iss.severity);
                const Icon = badge.Icon;
                return (
                  <div
                    key={idx}
                    style={{
                      padding: 12,
                      borderRadius: 10,
                      background: 'var(--bg-subtle)',
                      border: '1px solid var(--border)',
                    }}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4, flexWrap: 'wrap' }}>
                      <span
                        className="badge"
                        style={{ background: badge.bg, color: badge.color, display: 'inline-flex', alignItems: 'center', gap: 4 }}
                      >
                        <Icon size={11} /> {badge.label}
                      </span>
                      <strong style={{ fontSize: 13.5 }}>{iss.title}</strong>
                    </div>
                    <div style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5, marginBottom: 4 }}>{iss.detail}</div>
                    <div style={{ fontSize: 12.5, color: 'var(--text)' }}>
                      <Info size={12} color="var(--cyan)" style={{ verticalAlign: 'middle', marginRight: 5 }} />
                      {iss.suggestion}
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          {/* Optimized SQL & Recommended Indexes */}
          <div className="split-2" style={{ alignItems: 'start', marginBottom: 16 }}>
            <div className="card-flat">
              <div className="toolbar" style={{ marginBottom: 8 }}>
                <strong style={{ fontSize: 13.5 }}>Recommended Rewritten SQL</strong>
                <div className="toolbar-group">
                  <button type="button" className="btn btn-sm" onClick={() => copyText('opt', res.optimized_sql)}>
                    {copiedKey === 'opt' ? <Check size={13} color="var(--green)" /> : <Copy size={13} />} Copy
                  </button>
                  <button
                    type="button"
                    className="btn btn-sm btn-primary"
                    disabled={explaining}
                    onClick={() => runLiveExplain(res.optimized_sql)}
                  >
                    {explaining ? <InlineSpinner size={13} /> : <Play size={13} />}
                    {explaining ? 'Running...' : 'Run EXPLAIN in MySQL'}
                  </button>
                </div>
              </div>
              <pre className="code-panel mono">{res.optimized_sql}</pre>

              {res.notes?.length > 0 && (
                <div style={{ marginTop: 10, display: 'flex', flexDirection: 'column', gap: 6 }}>
                  {res.notes.map((n, i) => (
                    <div key={i} className="alert alert-info" style={{ fontSize: 12.5, padding: '8px 10px' }}>
                      {n}
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="card-flat">
              <div className="toolbar" style={{ marginBottom: 8 }}>
                <strong style={{ fontSize: 13.5 }}>
                  Recommended Composite Indexes ({(res.recommended_indexes || []).length})
                </strong>
              </div>
              {(res.recommended_indexes || []).length === 0 ? (
                <div style={{ fontSize: 13, color: 'var(--text-muted)', padding: 14 }}>
                  No additional secondary indexes needed (query uses PRIMARY KEY or no indexable predicates detected).
                </div>
              ) : (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {res.recommended_indexes.map((idxRec, i) => (
                    <div
                      key={i}
                      style={{
                        padding: 12,
                        borderRadius: 10,
                        background: 'var(--bg-subtle)',
                        border: '1px solid var(--border)',
                      }}
                    >
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 6, gap: 8 }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                          <span className="badge badge-cyan">{idxRec.table}</span>
                          {idxRec.columns.map((c) => (
                            <span key={c} className="nav-badge mono">
                              {c}
                            </span>
                          ))}
                        </div>
                        <button type="button" className="btn btn-sm" onClick={() => copyText(`idx-${i}`, idxRec.DDL || idxRec.ddl)}>
                          {copiedKey === `idx-${i}` ? <Check size={13} color="var(--green)" /> : <Copy size={13} />} Copy DDL
                        </button>
                      </div>
                      <pre className="code-panel mono" style={{ marginBottom: 6 }}>{idxRec.ddl}</pre>
                      <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>{idxRec.reason}</div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>

          {/* Live MySQL EXPLAIN Panel */}
          <div className="card-flat" style={{ marginBottom: 16 }}>
            <div className="toolbar" style={{ marginBottom: 8 }}>
              <strong style={{ fontSize: 13.5 }}>Live MySQL Sandbox EXPLAIN Plan</strong>
              {explainRes && !explainRes.error && (
                <span className="badge badge-cyan">{explainRes.row_count} plan step(s) · {explainRes.duration_ms}ms</span>
              )}
            </div>

            {!explainRes ? (
              <div style={{ padding: 20, textAlign: 'center', color: 'var(--text-dim)', fontSize: 13 }}>
                Click <strong>Run EXPLAIN in MySQL</strong> above to inspect the live InnoDB execution plan (`type`, `possible_keys`, `rows`, `Extra`) against `Dnyansons_sandbox`.
              </div>
            ) : explainRes.error ? (
              <div className="alert alert-err">{explainRes.error}</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      {explainRes.columns.map((col) => (
                        <th key={col} className="mono">{col}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {explainRes.rows.map((row, rIdx) => (
                      <tr key={rIdx}>
                        {row.map((cell, cIdx) => (
                          <td key={cIdx} className="mono">{cell}</td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </>
      )}

      <SnippetBar
        toolSlug="sql-optimizer"
        currentInput={sql}
        currentConfig={{ dialect }}
        onLoad={(txt, cfg) => {
          setSql(txt);
          if (cfg.dialect) setDialect(cfg.dialect);
          analyze(txt);
        }}
      />
    </div>
  );
}
