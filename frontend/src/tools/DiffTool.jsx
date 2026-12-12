import React, { useMemo, useState } from 'react';
import { GitCompare, Copy, Check, ArrowLeftRight } from 'lucide-react';
import SnippetBar from '../components/SnippetBar';

const SAMPLE_LEFT = `{
  "service": "dnyansons-api",
  "version": "1.2.0",
  "database": {
    "driver": "mysql",
    "poolSize": 25,
    "timeoutMs": 3000
  },
  "features": ["json", "sql", "jwt"]
}`;

const SAMPLE_RIGHT = `{
  "service": "dnyansons-api",
  "version": "1.3.0",
  "database": {
    "driver": "mysql",
    "poolSize": 50,
    "timeoutMs": 3000,
    "readReplica": true
  },
  "features": ["json", "sql", "jwt", "diff", "hash"]
}`;

function computeLineDiff(leftText, rightText, { ignoreWhitespace = false, ignoreCase = false } = {}) {
  const aLines = leftText.split(/\r?\n/);
  const bLines = rightText.split(/\r?\n/);

  const normalize = (line) => {
    let s = ignoreWhitespace ? line.replace(/\s+/g, ' ').trim() : line;
    if (ignoreCase) s = s.toLowerCase();
    return s;
  };

  const n = aLines.length;
  const m = bLines.length;
  const dp = Array.from({ length: n + 1 }, () => new Array(m + 1).fill(0));

  for (let i = n - 1; i >= 0; i -= 1) {
    for (let j = m - 1; j >= 0; j -= 1) {
      if (normalize(aLines[i]) === normalize(bLines[j])) {
        dp[i][j] = dp[i + 1][j + 1] + 1;
      } else {
        dp[i][j] = Math.max(dp[i + 1][j], dp[i][j + 1]);
      }
    }
  }

  const ops = [];
  let i = 0;
  let j = 0;
  let oldLine = 1;
  let newLine = 1;
  while (i < n && j < m) {
    if (normalize(aLines[i]) === normalize(bLines[j])) {
      ops.push({ type: 'same', left: aLines[i], right: bLines[j], oldNo: oldLine, newNo: newLine });
      i += 1;
      j += 1;
      oldLine += 1;
      newLine += 1;
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      ops.push({ type: 'del', left: aLines[i], oldNo: oldLine, newNo: null });
      i += 1;
      oldLine += 1;
    } else {
      ops.push({ type: 'add', right: bLines[j], oldNo: null, newNo: newLine });
      j += 1;
      newLine += 1;
    }
  }
  while (i < n) {
    ops.push({ type: 'del', left: aLines[i], oldNo: oldLine, newNo: null });
    i += 1;
    oldLine += 1;
  }
  while (j < m) {
    ops.push({ type: 'add', right: bLines[j], oldNo: null, newNo: newLine });
    j += 1;
    newLine += 1;
  }
  return ops;
}

export default function DiffTool() {
  const [left, setLeft] = useState(SAMPLE_LEFT);
  const [right, setRight] = useState(SAMPLE_RIGHT);
  const [viewMode, setViewMode] = useState('unified');
  const [ignoreWhitespace, setIgnoreWhitespace] = useState(false);
  const [ignoreCase, setIgnoreCase] = useState(false);
  const [copied, setCopied] = useState(false);

  const ops = useMemo(
    () => computeLineDiff(left, right, { ignoreWhitespace, ignoreCase }),
    [left, right, ignoreWhitespace, ignoreCase]
  );

  const stats = useMemo(() => {
    let added = 0;
    let removed = 0;
    let same = 0;
    ops.forEach((op) => {
      if (op.type === 'add') added += 1;
      else if (op.type === 'del') removed += 1;
      else same += 1;
    });
    return { added, removed, same };
  }, [ops]);

  const unifiedPatch = useMemo(
    () =>
      ops
        .map((op) => {
          if (op.type === 'add') return `+ ${op.right}`;
          if (op.type === 'del') return `- ${op.left}`;
          return `  ${op.left}`;
        })
        .join('\n'),
    [ops]
  );

  const copyPatch = async () => {
    await navigator.clipboard.writeText(unifiedPatch);
    setCopied(true);
    setTimeout(() => setCopied(false), 1400);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <GitCompare size={18} color="#6366f1" /> Text &amp; Code Diff Checker
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Compare JSON payloads, SQL queries, configs, or code line-by-line cleanly in your browser.
          </div>
        </div>

        <div className="toolbar-group">
          <div className="segmented">
            <button type="button" className={`seg-btn ${viewMode === 'unified' ? 'active' : ''}`} onClick={() => setViewMode('unified')}>
              Unified
            </button>
            <button type="button" className={`seg-btn ${viewMode === 'split' ? 'active' : ''}`} onClick={() => setViewMode('split')}>
              Split
            </button>
          </div>
          <button
            type="button"
            className={`btn btn-sm ${ignoreWhitespace ? 'btn-primary' : ''}`}
            onClick={() => setIgnoreWhitespace((v) => !v)}
          >
            Ignore Whitespace
          </button>
          <button
            type="button"
            className={`btn btn-sm ${ignoreCase ? 'btn-primary' : ''}`}
            onClick={() => setIgnoreCase((v) => !v)}
          >
            Ignore Case
          </button>
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => {
              const prevLeft = left;
              setLeft(right);
              setRight(prevLeft);
            }}
          >
            <ArrowLeftRight size={13} /> Swap
          </button>
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => {
              setLeft(SAMPLE_LEFT);
              setRight(SAMPLE_RIGHT);
            }}
          >
            Sample
          </button>
        </div>
      </div>

      <div className="stat-row">
        <span className="stat-chip" style={{ color: 'var(--green)' }}>
          Additions: <strong>+{stats.added}</strong>
        </span>
        <span className="stat-chip" style={{ color: 'var(--rose)' }}>
          Removals: <strong>-{stats.removed}</strong>
        </span>
        <span className="stat-chip">
          Unchanged: <strong>{stats.same}</strong>
        </span>
      </div>

      <div className="split-2" style={{ marginBottom: 16 }}>
        <div className="panel">
          <div className="panel-header">
            <span className="panel-title">Original (Left)</span>
            <button type="button" className="btn btn-sm btn-ghost" onClick={() => setLeft('')}>
              Clear
            </button>
          </div>
          <textarea
            className="textarea"
            rows={10}
            value={left}
            onChange={(e) => setLeft(e.target.value)}
            placeholder="Paste original text or code..."
          />
        </div>

        <div className="panel">
          <div className="panel-header">
            <span className="panel-title">Modified (Right)</span>
            <button type="button" className="btn btn-sm btn-ghost" onClick={() => setRight('')}>
              Clear
            </button>
          </div>
          <textarea
            className="textarea"
            rows={10}
            value={right}
            onChange={(e) => setRight(e.target.value)}
            placeholder="Paste modified text or code..."
          />
        </div>
      </div>

      <div className="panel">
        <div className="panel-header">
          <span className="panel-title">Diff Result ({viewMode === 'unified' ? 'Unified Patch' : 'Side-by-Side'})</span>
          <button type="button" className="btn btn-sm" onClick={copyPatch}>
            {copied ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
            {copied ? 'Copied' : 'Copy Diff'}
          </button>
        </div>
        <div style={{ overflowX: 'auto' }}>
          {viewMode === 'unified' ? (
            <div className="mono" style={{ fontSize: 12.5, lineHeight: 1.65 }}>
              {ops.map((op, idx) => {
                const bg =
                  op.type === 'add'
                    ? 'rgba(16, 185, 129, 0.14)'
                    : op.type === 'del'
                      ? 'rgba(244, 63, 94, 0.14)'
                      : 'transparent';
                const color =
                  op.type === 'add' ? 'var(--green)' : op.type === 'del' ? 'var(--rose)' : 'var(--text)';
                const prefix = op.type === 'add' ? '+' : op.type === 'del' ? '-' : ' ';
                const text = op.type === 'add' ? op.right : op.left;
                return (
                  <div
                    key={idx}
                    style={{
                      display: 'grid',
                      gridTemplateColumns: '42px 42px 20px 1fr',
                      gap: 6,
                      padding: '2px 12px',
                      background: bg,
                      color,
                      whiteSpace: 'pre-wrap',
                      overflowWrap: 'anywhere',
                    }}
                  >
                    <span style={{ color: 'var(--text-dim)' }}>{op.oldNo ?? ''}</span>
                    <span style={{ color: 'var(--text-dim)' }}>{op.newNo ?? ''}</span>
                    <strong>{prefix}</strong>
                    <span>{text || ' '}</span>
                  </div>
                );
              })}
            </div>
          ) : (
            <div className="mono" style={{ fontSize: 12.5, lineHeight: 1.65 }}>
              {ops.map((op, idx) => (
                <div
                  key={idx}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '40px minmax(0, 1fr) 40px minmax(0, 1fr)',
                    borderBottom: '1px solid var(--border)',
                  }}
                >
                  <div style={{ padding: '3px 8px', color: 'var(--text-dim)', background: op.type === 'del' ? 'rgba(244, 63, 94, 0.14)' : 'var(--bg-subtle)' }}>
                    {op.oldNo ?? ''}
                  </div>
                  <div
                    style={{
                      padding: '3px 10px',
                      whiteSpace: 'pre-wrap',
                      overflowWrap: 'anywhere',
                      background: op.type === 'del' ? 'rgba(244, 63, 94, 0.14)' : 'transparent',
                      color: op.type === 'del' ? 'var(--rose)' : 'var(--text)',
                    }}
                  >
                    {op.type === 'add' ? '' : op.left}
                  </div>
                  <div style={{ padding: '3px 8px', color: 'var(--text-dim)', borderLeft: '1px solid var(--border)', background: op.type === 'add' ? 'rgba(16, 185, 129, 0.14)' : 'var(--bg-subtle)' }}>
                    {op.newNo ?? ''}
                  </div>
                  <div
                    style={{
                      padding: '3px 10px',
                      whiteSpace: 'pre-wrap',
                      overflowWrap: 'anywhere',
                      background: op.type === 'add' ? 'rgba(16, 185, 129, 0.14)' : 'transparent',
                      color: op.type === 'add' ? 'var(--green)' : 'var(--text)',
                    }}
                  >
                    {op.type === 'del' ? '' : op.right}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      <SnippetBar
        toolSlug="diff"
        currentInput={JSON.stringify({ left, right })}
        currentConfig={{ viewMode, ignoreWhitespace, ignoreCase }}
        onLoad={(payload, cfg) => {
          try {
            const parsed = JSON.parse(payload);
            if (typeof parsed.left === 'string') setLeft(parsed.left);
            if (typeof parsed.right === 'string') setRight(parsed.right);
          } catch {
            setLeft(payload);
          }
          if (cfg.viewMode) setViewMode(cfg.viewMode);
          if (typeof cfg.ignoreWhitespace === 'boolean') setIgnoreWhitespace(cfg.ignoreWhitespace);
          if (typeof cfg.ignoreCase === 'boolean') setIgnoreCase(cfg.ignoreCase);
        }}
      />
    </div>
  );
}
