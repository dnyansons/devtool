import React, { useEffect, useState } from 'react';
import { Database, Copy, Check, Minimize2 } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

const SAMPLE_SQL = `with paid_orders as (select customer_id, count(*) as order_count, sum(amount) as total_revenue from orders where status = 'paid' and created_at >= '2026-01-01' group by customer_id) select c.id, c.name, coalesce(p.order_count, 0) as orders, coalesce(p.total_revenue, 0) as revenue from customers c left join paid_orders p on p.customer_id = c.id order by revenue desc, c.id asc limit 25;`;

export default function SqlTool() {
  const [input, setInput] = useState(SAMPLE_SQL);
  const [mode, setMode] = useState('format');
  const [uppercase, setUppercase] = useState(true);
  const [indent, setIndent] = useState(2);
  const [res, setRes] = useState({ output: '', tokens: 0 });
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await api.sqlTool({ input, mode, uppercase, indent });
        setRes(data);
      } catch {
        // ignore transient errors
      }
    }, 120);
    return () => clearTimeout(t);
  }, [input, mode, uppercase, indent]);

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 10 }}>
            <Database size={22} color="#10b981" /> SQL Formatter
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Beautify SQL queries with clause indentation and keyword casing, or minify to a single line.
          </div>
        </div>

        <div className="toolbar-group">
          <div className="segmented">
            <button type="button" className={`seg-btn ${mode === 'format' ? 'active' : ''}`} onClick={() => setMode('format')}>
              Beautify
            </button>
            <button type="button" className={`seg-btn ${mode === 'minify' ? 'active' : ''}`} onClick={() => setMode('minify')}>
              <Minimize2 size={12} style={{ marginRight: 4 }} />
              Minify
            </button>
          </div>
          <button
            type="button"
            className={`btn btn-sm ${uppercase ? 'btn-primary' : ''}`}
            onClick={() => setUppercase((u) => !u)}
          >
            {uppercase ? 'UPPERCASE' : 'lowercase'}
          </button>
          <select className="select" style={{ width: 110 }} value={indent} onChange={(e) => setIndent(Number(e.target.value))}>
            <option value={2}>2 Spaces</option>
            <option value={4}>4 Spaces</option>
          </select>
          <button type="button" className="btn btn-sm" onClick={() => setInput(SAMPLE_SQL)}>
            Sample
          </button>
        </div>
      </div>

      <div className="split-2">
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Raw SQL</strong>
            <span style={{ fontSize: 12, color: 'var(--text-dim)' }}>{res.tokens} tokens</span>
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 360 }}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Paste SQL query here..."
            spellCheck={false}
          />
        </div>

        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Formatted SQL</strong>
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => {
                navigator.clipboard?.writeText(res.output || '');
                setCopied(true);
                setTimeout(() => setCopied(false), 1400);
              }}
            >
              {copied ? <Check size={14} color="var(--green)" /> : <Copy size={14} />}
              <span>{copied ? 'Copied' : 'Copy'}</span>
            </button>
          </div>
          <pre className="code-panel mono" style={{ minHeight: 360, maxHeight: 460 }}>
            {res.output || '-- Formatted SQL appears here'}
          </pre>
        </div>
      </div>

      <SnippetBar
        toolSlug="sql"
        currentInput={input}
        currentConfig={{ mode, uppercase, indent }}
        onLoad={(txt, cfg) => {
          setInput(txt);
          if (cfg.mode) setMode(cfg.mode);
          if (typeof cfg.uppercase === 'boolean') setUppercase(cfg.uppercase);
          if (cfg.indent) setIndent(cfg.indent);
        }}
      />
    </div>
  );
}
