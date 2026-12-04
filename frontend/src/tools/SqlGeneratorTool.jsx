import React, { useEffect, useState } from 'react';
import { Wand2, Sparkles, Play, Copy, Check, Settings2 } from 'lucide-react';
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

const PROMPT_PRESETS = [
  'Top 5 customers by total paid revenue in 2026',
  'Find highest-paid employee per department',
  'Average salary and headcount per department',
  'Monthly paid revenue trend',
  'Customers with zero paid orders',
];

export default function SqlGeneratorTool() {
  const [prompt, setPrompt] = useState(PROMPT_PRESETS[0]);
  const [schemaSQL, setSchemaSQL] = useState(DEFAULT_SCHEMA);
  const [dialect, setDialect] = useState('mysql');
  const [showSchema, setShowSchema] = useState(false);
  const [showLLM, setShowLLM] = useState(false);
  const [apiKey, setApiKey] = useState('');
  const [res, setRes] = useState(null);
  const [runRes, setRunRes] = useState(null);
  const [generating, setGenerating] = useState(false);
  const [running, setRunning] = useState(false);
  const [copied, setCopied] = useState(false);

  const generate = async (nextPrompt = prompt) => {
    if (!nextPrompt.trim()) return;
    setGenerating(true);
    setRunRes(null);
    try {
      const data = await api.sqlGenerator({
        prompt: nextPrompt,
        schema_sql: schemaSQL,
        dialect,
        api_key: apiKey,
      });
      setRes(data);
    } finally {
      setGenerating(false);
    }
  };

  useEffect(() => {
    generate().catch(() => {});
  }, []);

  const runLiveSandbox = async () => {
    if (!res?.sql) return;
    setRunning(true);
    try {
      const data = await api.sqlRun({ sql: res.sql });
      setRunRes(data);
    } finally {
      setRunning(false);
    }
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Wand2 size={18} color="#06b6d4" /> AI SQL Generator
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Describe your query in plain English, inspect clause reasoning, and execute directly on live MySQL sandbox tables.
          </div>
        </div>

        <div className="toolbar-group">
          <select className="select" style={{ width: 130 }} value={dialect} onChange={(e) => setDialect(e.target.value)}>
            <option value="mysql">MySQL 8</option>
            <option value="postgresql">PostgreSQL</option>
          </select>
          <button type="button" className={`btn btn-sm ${showSchema ? 'btn-primary' : ''}`} onClick={() => setShowSchema((v) => !v)}>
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
            placeholder="Optional OpenAI API Key (defaults to built-in schema-aware SQL engine)"
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
          />
        </div>
      )}

      <div className="card-flat" style={{ marginBottom: 16 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 12 }}>
          {PROMPT_PRESETS.map((p) => (
            <button
              key={p}
              type="button"
              className={`btn btn-sm ${prompt === p ? 'btn-primary' : ''}`}
              onClick={() => {
                setPrompt(p);
                generate(p);
              }}
            >
              {p}
            </button>
          ))}
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10 }}>
          <input
            className="input"
            style={{ flex: '1 1 260px' }}
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            placeholder="e.g., Show average salary per department ordered highest first..."
            onKeyDown={(e) => {
              if (e.key === 'Enter') generate();
            }}
          />
          <button type="button" className="btn btn-primary" disabled={generating} onClick={() => generate()}>
            {generating ? <InlineSpinner size={15} /> : <Sparkles size={15} />}
            {generating ? 'Generating...' : 'Generate SQL'}
          </button>
        </div>
      </div>

      {showSchema && (
        <div className="card-flat" style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 13, fontWeight: 700, marginBottom: 8 }}>Schema Context (DDL)</div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 200 }}
            value={schemaSQL}
            onChange={(e) => setSchemaSQL(e.target.value)}
            spellCheck={false}
          />
        </div>
      )}

      {res && (
        <div className="split-2" style={{ alignItems: 'start' }}>
          <div className="card-flat">
            <div className="toolbar" style={{ marginBottom: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <strong style={{ fontSize: 13 }}>Generated SQL</strong>
                <span className="badge badge-accent">{res.mode}</span>
              </div>
              <div className="toolbar-group">
                <button
                  type="button"
                  className="btn btn-sm"
                  onClick={() => {
                    navigator.clipboard?.writeText(res.sql || '');
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1400);
                  }}
                >
                  {copied ? <Check size={13} color="var(--green)" /> : <Copy size={13} />} Copy
                </button>
                <button type="button" className="btn btn-sm btn-primary" disabled={running} onClick={runLiveSandbox}>
                  {running ? <InlineSpinner size={13} /> : <Play size={13} />}
                  {running ? 'Running...' : 'Test in Live MySQL'}
                </button>
              </div>
            </div>

            <pre className="code-panel mono">{res.sql}</pre>

            <div style={{ marginTop: 12, fontSize: 13, color: 'var(--text-muted)' }}>
              {res.explanation}
            </div>

            {res.clauses?.length > 0 && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 6, marginTop: 12 }}>
                {res.clauses.map((c, i) => (
                  <div key={i} style={{ fontSize: 12.5, padding: '6px 10px', borderRadius: 8, background: 'var(--bg-subtle)' }}>
                    <strong className="mono" style={{ color: 'var(--cyan)', marginRight: 8 }}>{c.clause}</strong>
                    <span style={{ color: 'var(--text-muted)' }}>{c.detail}</span>
                  </div>
                ))}
              </div>
            )}
          </div>

          <div className="card-flat">
            <div className="toolbar" style={{ marginBottom: 8 }}>
              <strong style={{ fontSize: 13 }}>Live MySQL Sandbox Results</strong>
              {runRes && !runRes.error && (
                <span className="badge badge-cyan">{runRes.row_count} rows · {runRes.duration_ms}ms</span>
              )}
            </div>

            {!runRes ? (
              <div style={{ padding: 24, textAlign: 'center', color: 'var(--text-dim)', fontSize: 13 }}>
                Click <strong>Test in Live MySQL</strong> to execute this query against the seeded `Dnyansons_sandbox` tables (`customers`, `orders`, `employees`, `departments`).
              </div>
            ) : runRes.error ? (
              <div className="alert alert-err">{runRes.error}</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      {runRes.columns.map((col) => (
                        <th key={col} className="mono">{col}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {runRes.rows.map((row, rIdx) => (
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
        </div>
      )}

      <SnippetBar
        toolSlug="sql-generator"
        currentInput={prompt}
        currentConfig={{ dialect }}
        onLoad={(txt, cfg) => {
          setPrompt(txt);
          if (cfg.dialect) setDialect(cfg.dialect);
          generate(txt);
        }}
      />
    </div>
  );
}
