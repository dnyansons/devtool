import React, { useEffect, useState } from 'react';
import { FileCode2, Sparkles, AlertTriangle, CheckCircle2, Settings2 } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';
import { InlineSpinner } from '../components/Loader';

const SAMPLES = {
  go: `package main

import (
	"context"
	"fmt"
	"time"
)

type Worker struct {
	ID int
}

func (w Worker) fetch(ctx context.Context) (string, error) {
	ch := make(chan string)
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch <- fmt.Sprintf("worker-%d-done", w.ID)
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}`,
  php: `<?php
readonly class InvoiceService {
    public function __construct(private PDO $pdo) {}

    public function markAll(array &$items): void {
        foreach ($items as &$item) {
            if ($item == 'paid') {
                $item = strtoupper($item);
            }
        }
    }
}`,
  sql: `WITH ranked AS (
    SELECT d.name AS department, e.name AS employee, e.salary,
           DENSE_RANK() OVER (PARTITION BY e.department_id ORDER BY e.salary DESC) AS rnk
    FROM employees e
    LEFT JOIN departments d ON d.id = e.department_id
)
SELECT * FROM ranked WHERE rnk = 1;`,
};

export default function ExplainCodeTool() {
  const [code, setCode] = useState(SAMPLES.go);
  const [language, setLanguage] = useState('auto');
  const [detail, setDetail] = useState('deep');
  const [showLLM, setShowLLM] = useState(false);
  const [apiKey, setApiKey] = useState('');
  const [apiBase, setApiBase] = useState('');
  const [model, setModel] = useState('');
  const [loading, setLoading] = useState(false);
  const [res, setRes] = useState(null);
  const [err, setErr] = useState('');

  const analyze = async (targetCode = code, targetLang = language) => {
    if (!targetCode.trim()) return;
    setLoading(true);
    setErr('');
    try {
      const data = await api.explainCode({
        code: targetCode,
        language: targetLang,
        detail,
        api_key: apiKey,
        api_base: apiBase,
        model,
      });
      setRes(data);
    } catch (e) {
      setErr(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    analyze();
  }, []);

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <FileCode2 size={18} color="#8b5cf6" /> AI Code Explainer
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Instant line-by-line walkthrough, AST symbol extraction, complexity check, and pitfall alerts.
          </div>
        </div>

        <div className="toolbar-group">
          <select className="select" style={{ width: 130 }} value={language} onChange={(e) => setLanguage(e.target.value)}>
            <option value="auto">Auto-Detect</option>
            <option value="go">Go</option>
            <option value="php">PHP</option>
            <option value="sql">SQL</option>
            <option value="js">JavaScript</option>
          </select>
          <button type="button" className="btn btn-sm" onClick={() => { setCode(SAMPLES.go); setLanguage('auto'); analyze(SAMPLES.go, 'auto'); }}>
            Go Sample
          </button>
          <button type="button" className="btn btn-sm" onClick={() => { setCode(SAMPLES.php); setLanguage('auto'); analyze(SAMPLES.php, 'auto'); }}>
            PHP Sample
          </button>
          <button type="button" className="btn btn-sm" onClick={() => { setCode(SAMPLES.sql); setLanguage('auto'); analyze(SAMPLES.sql, 'auto'); }}>
            SQL Sample
          </button>
          <button type="button" className="btn btn-sm" onClick={() => setShowLLM((v) => !v)}>
            <Settings2 size={14} /> LLM Key
          </button>
          <button type="button" className="btn btn-primary btn-sm" disabled={loading} onClick={() => analyze()}>
            {loading ? <InlineSpinner size={14} /> : <Sparkles size={14} />}
            {loading ? 'Analyzing...' : 'Explain Code'}
          </button>
        </div>
      </div>

      {showLLM && (
        <div className="card-flat" style={{ marginBottom: 14, display: 'flex', flexWrap: 'wrap', gap: 10 }}>
          <input
            className="input mono"
            style={{ flex: '1 1 220px' }}
            type="password"
            placeholder="Optional OpenAI-compatible API Key (uses built-in AST engine if blank)"
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
          />
          <input
            className="input mono"
            style={{ flex: '1 1 180px' }}
            placeholder="Optional Base URL (default OpenAI)"
            value={apiBase}
            onChange={(e) => setApiBase(e.target.value)}
          />
          <input
            className="input mono"
            style={{ flex: '0 1 160px' }}
            placeholder="Model (gpt-4o-mini)"
            value={model}
            onChange={(e) => setModel(e.target.value)}
          />
        </div>
      )}

      {err && <div className="alert alert-err" style={{ marginBottom: 14 }}>{err}</div>}

      <div className="split-2" style={{ alignItems: 'start' }}>
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Source Code</strong>
            <span className="badge badge-cyan">{res?.language || language}</span>
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 380 }}
            value={code}
            onChange={(e) => setCode(e.target.value)}
            placeholder="Paste Go, PHP, SQL, or JavaScript code..."
            spellCheck={false}
          />
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          {res && (
            <>
              <div className="card-flat">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8, flexWrap: 'wrap', gap: 8 }}>
                  <strong style={{ fontSize: 14 }}>Summary</strong>
                  <div style={{ display: 'flex', gap: 6 }}>
                    <span className="badge badge-accent">{res.mode}</span>
                    <span className="badge badge-cyan">{res.line_count} lines</span>
                  </div>
                </div>
                <p style={{ margin: '0 0 10px 0', fontSize: 13.5 }}>{res.summary}</p>
                <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
                  <strong>Complexity:</strong> {res.complexity}
                </div>
              </div>

              {res.pitfalls?.length > 0 && (
                <div className="card-flat" style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                  <strong style={{ fontSize: 13 }}>Detected Pitfalls & Edge Cases</strong>
                  {res.pitfalls.map((p, i) => (
                    <div key={i} className={`alert ${p.severity === 'warn' ? 'alert-err' : 'alert-info'}`}>
                      <AlertTriangle size={16} style={{ flexShrink: 0, marginTop: 2 }} />
                      <span>{p.message}</span>
                    </div>
                  ))}
                </div>
              )}

              {res.symbols?.length > 0 && (
                <div className="card-flat">
                  <strong style={{ fontSize: 13, display: 'block', marginBottom: 8 }}>Extracted Symbols</strong>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    {res.symbols.map((s, i) => (
                      <span key={i} className="badge badge-accent mono">
                        {s.kind}: {s.name} (L{s.line})
                      </span>
                    ))}
                  </div>
                </div>
              )}

              <div className="card-flat">
                <strong style={{ fontSize: 13, display: 'block', marginBottom: 10 }}>Walkthrough</strong>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {(res.walkthrough || []).map((w, i) => (
                    <div
                      key={i}
                      style={{
                        padding: '10px 12px',
                        borderRadius: 10,
                        background: 'var(--bg-subtle)',
                        border: '1px solid var(--border)',
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 }}>
                        <span className="badge badge-cyan mono">{w.lines}</span>
                        <strong style={{ fontSize: 13 }}>{w.title}</strong>
                      </div>
                      <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>{w.detail}</div>
                    </div>
                  ))}
                </div>
              </div>

              {res.suggestions?.length > 0 && (
                <div className="card-flat">
                  <strong style={{ fontSize: 13, display: 'block', marginBottom: 8 }}>Recommendations</strong>
                  {res.suggestions.map((s, i) => (
                    <div key={i} style={{ display: 'flex', gap: 8, fontSize: 13, color: 'var(--text-muted)', marginBottom: 4 }}>
                      <CheckCircle2 size={15} color="var(--green)" style={{ flexShrink: 0, marginTop: 3 }} />
                      <span>{s}</span>
                    </div>
                  ))}
                </div>
              )}
            </>
          )}
        </div>
      </div>

      <SnippetBar
        toolSlug="explain-code"
        currentInput={code}
        currentConfig={{ language, detail }}
        onLoad={(txt, cfg) => {
          setCode(txt);
          if (cfg.language) setLanguage(cfg.language);
          if (cfg.detail) setDetail(cfg.detail);
          analyze(txt, cfg.language || 'auto');
        }}
      />
    </div>
  );
}
