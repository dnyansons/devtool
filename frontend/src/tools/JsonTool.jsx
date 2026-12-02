import React, { useEffect, useState } from 'react';
import { Braces, CheckCircle2, AlertTriangle, Copy, Check, Minimize2, ArrowDownAZ } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

const SAMPLE_JSON = `{
  "service": "Dnyansons-api",
  "version": "2.4.0",
  "database": { "engine": "MySQL", "port": 3306, "pool": { "maxOpen": 20, "idle": 5 } },
  "features": ["json-formatter", "jwt-decoder", "cron-builder"],
  "active": true
}`;

function JsonTreeNode({ name, value, depth = 0 }) {
  const [collapsed, setCollapsed] = useState(depth > 2);
  const isArr = Array.isArray(value);
  const isObj = value !== null && typeof value === 'object';

  if (!isObj) {
    let color = '#a5f3fc';
    if (typeof value === 'number') color = '#fbbf24';
    else if (typeof value === 'boolean') color = '#c084fc';
    else if (value === null) color = '#fb7185';
    return (
      <div className="mono" style={{ paddingLeft: depth * 16, fontSize: 12.5, lineHeight: 1.7 }}>
        {name !== null && <span style={{ color: '#93c5fd' }}>"{name}": </span>}
        <span style={{ color }}>{typeof value === 'string' ? `"${value}"` : String(value)}</span>
      </div>
    );
  }

  const entries = isArr ? value.map((v, i) => [String(i), v]) : Object.entries(value);
  return (
    <div className="mono" style={{ paddingLeft: depth * 16, fontSize: 12.5, lineHeight: 1.7 }}>
      <span
        onClick={() => setCollapsed((c) => !c)}
        style={{ cursor: 'pointer', userSelect: 'none', color: '#cbd5e1' }}
      >
        <span style={{ color: 'var(--accent-hover)', marginRight: 6 }}>{collapsed ? '▸' : '▾'}</span>
        {name !== null && <span style={{ color: '#93c5fd' }}>"{name}": </span>}
        <span style={{ color: '#64748b' }}>
          {isArr ? `[${entries.length}]` : `{${entries.length}}`}
        </span>
      </span>
      {!collapsed && entries.map(([k, v]) => <JsonTreeNode key={k} name={isArr ? null : k} value={v} depth={depth + 1} />)}
    </div>
  );
}

export default function JsonTool() {
  const [input, setInput] = useState(SAMPLE_JSON);
  const [indent, setIndent] = useState('2');
  const [sortKeys, setSortKeys] = useState(false);
  const [mode, setMode] = useState('format');
  const [viewTab, setViewTab] = useState('formatted');
  const [result, setResult] = useState(null);
  const [copied, setCopied] = useState(false);

  const run = async (nextInput = input, nextMode = mode, nextIndent = indent, nextSort = sortKeys) => {
    try {
      const res = await api.jsonTool({
        input: nextInput,
        mode: nextMode,
        indent: nextIndent,
        sort_keys: nextSort,
      });
      setResult(res);
    } catch (e) {
      setResult({ valid: false, error: e.message, stats: {} });
    }
  };

  useEffect(() => {
    const t = setTimeout(() => run(), 150);
    return () => clearTimeout(t);
  }, [input, mode, indent, sortKeys]);

  let parsedTree = null;
  if (result?.valid && result?.output) {
    try {
      parsedTree = JSON.parse(result.output);
    } catch {
      parsedTree = null;
    }
  }

  const copyOutput = () => {
    if (!result?.output) return;
    navigator.clipboard?.writeText(result.output);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 10 }}>
            <Braces size={22} color="#6366f1" /> JSON Formatter & Validator
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Validate syntax with exact line/column diagnostics, beautify, minify, sort keys, or browse tree view.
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
          <select className="select" style={{ width: 115 }} value={indent} onChange={(e) => setIndent(e.target.value)}>
            <option value="2">2 Spaces</option>
            <option value="4">4 Spaces</option>
            <option value="tab">Tab</option>
          </select>
          <button
            type="button"
            className={`btn btn-sm ${sortKeys ? 'btn-primary' : ''}`}
            onClick={() => setSortKeys((v) => !v)}
          >
            <ArrowDownAZ size={14} /> Sort Keys
          </button>
          <button type="button" className="btn btn-sm" onClick={() => setInput(SAMPLE_JSON)}>
            Sample
          </button>
          <button type="button" className="btn btn-sm btn-ghost" onClick={() => setInput('')}>
            Clear
          </button>
        </div>
      </div>

      {result && (
        <div className={`alert ${result.valid ? 'alert-ok' : 'alert-err'}`} style={{ marginBottom: 14 }}>
          {result.valid ? <CheckCircle2 size={17} /> : <AlertTriangle size={17} />}
          <div style={{ flex: 1, display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', gap: 10 }}>
            <div>
              {result.valid ? (
                <strong>Valid JSON</strong>
              ) : (
                <span>
                  <strong>Invalid JSON</strong>
                  {result.stats?.line ? ` (Line ${result.stats.line}, Col ${result.stats.column})` : ''}: {result.error}
                </span>
              )}
            </div>
            {result.valid && (
              <div style={{ display: 'flex', gap: 12, fontSize: 12 }}>
                <span>Type: <strong>{result.stats.root_type}</strong></span>
                <span>Keys: <strong>{result.stats.keys}</strong></span>
                <span>Depth: <strong>{result.stats.max_depth}</strong></span>
                <span>Size: <strong>{result.stats.bytes} B</strong></span>
              </div>
            )}
          </div>
        </div>
      )}

      <div className="split-2">
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Input JSON</strong>
            <span style={{ fontSize: 12, color: 'var(--text-dim)' }}>{input.length} chars</span>
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 380 }}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Paste raw JSON here..."
            spellCheck={false}
          />
        </div>

        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <div className="segmented">
              <button
                type="button"
                className={`seg-btn ${viewTab === 'formatted' ? 'active' : ''}`}
                onClick={() => setViewTab('formatted')}
              >
                Output
              </button>
              <button
                type="button"
                className={`seg-btn ${viewTab === 'tree' ? 'active' : ''}`}
                onClick={() => setViewTab('tree')}
              >
                Tree Inspector
              </button>
            </div>
            <button type="button" className="btn btn-sm" onClick={copyOutput} disabled={!result?.output}>
              {copied ? <Check size={14} color="var(--green)" /> : <Copy size={14} />}
              <span>{copied ? 'Copied' : 'Copy'}</span>
            </button>
          </div>

          {viewTab === 'formatted' ? (
            <pre className="code-panel mono" style={{ minHeight: 380, maxHeight: 460 }}>
              {result?.output || '// Formatted output appears here'}
            </pre>
          ) : (
            <div className="code-panel" style={{ minHeight: 380, maxHeight: 460, overflowY: 'auto' }}>
              {parsedTree !== null ? (
                <JsonTreeNode name={null} value={parsedTree} />
              ) : (
                <span style={{ color: '#94a3b8' }}>Provide valid JSON to inspect tree structure.</span>
              )}
            </div>
          )}
        </div>
      </div>

      <SnippetBar
        toolSlug="json"
        currentInput={input}
        currentConfig={{ indent, sortKeys, mode }}
        onLoad={(txt, cfg) => {
          setInput(txt);
          if (cfg.indent) setIndent(cfg.indent);
          if (typeof cfg.sortKeys === 'boolean') setSortKeys(cfg.sortKeys);
          if (cfg.mode) setMode(cfg.mode);
        }}
      />
    </div>
  );
}
