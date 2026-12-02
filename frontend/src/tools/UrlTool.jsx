import React, { useEffect, useState } from 'react';
import { Link2, Copy, Check, Plus, Trash2 } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

const SAMPLE_URL = 'https://api.Dnyansons.io/v2/search?q=go+mysql+react&category=interview&limit=25#results';

export default function UrlTool() {
  const [mode, setMode] = useState('encode');
  const [component, setComponent] = useState(true);
  const [input, setInput] = useState(SAMPLE_URL);
  const [res, setRes] = useState({ output: '', params: [] });
  const [params, setParams] = useState([]);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await api.urlTool({ input, mode, component });
        setRes(data);
        if (data.params) setParams(data.params);
      } catch (e) {
        setRes({ output: '', error: e.message });
      }
    }, 120);
    return () => clearTimeout(t);
  }, [input, mode, component]);

  const rebuildFromParams = async (nextParams) => {
    setParams(nextParams);
    try {
      const built = await api.urlTool({
        mode: 'build',
        scheme: res.scheme || 'https',
        host: res.host ? (res.port ? `${res.host}:${res.port}` : res.host) : 'example.com',
        path: res.path || '/',
        fragment: res.fragment || '',
        params: nextParams,
      });
      if (built.output) setInput(built.output);
    } catch {
      // ignore
    }
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 10 }}>
            <Link2 size={22} color="#f59e0b" /> URL Encoder / Decoder & Inspector
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Encode or decode URLs/query components and edit query parameters interactively.
          </div>
        </div>

        <div className="toolbar-group">
          <div className="segmented">
            <button type="button" className={`seg-btn ${mode === 'encode' ? 'active' : ''}`} onClick={() => setMode('encode')}>
              Encode
            </button>
            <button type="button" className={`seg-btn ${mode === 'decode' ? 'active' : ''}`} onClick={() => setMode('decode')}>
              Decode
            </button>
          </div>
          <button
            type="button"
            className={`btn btn-sm ${component ? 'btn-primary' : ''}`}
            onClick={() => setComponent((v) => !v)}
          >
            {component ? 'Component Mode' : 'Full URI Mode'}
          </button>
          <button type="button" className="btn btn-sm" onClick={() => setInput(SAMPLE_URL)}>
            Sample
          </button>
        </div>
      </div>

      {res.error && <div className="alert alert-err" style={{ marginBottom: 14 }}>{res.error}</div>}

      <div className="split-2">
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Input</strong>
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 160 }}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            spellCheck={false}
          />
        </div>

        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Output</strong>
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
          <textarea className="textarea mono" style={{ minHeight: 160 }} value={res.output || ''} readOnly />
        </div>
      </div>

      <div className="card-flat" style={{ marginTop: 16 }}>
        <div className="toolbar" style={{ marginBottom: 10 }}>
          <strong style={{ fontSize: 14 }}>Query Parameters Inspector & Builder</strong>
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => rebuildFromParams([...params, { key: 'param', value: 'value' }])}
          >
            <Plus size={14} /> Add Param
          </button>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, marginBottom: 12, fontSize: 12 }}>
          <span className="badge badge-accent">Scheme: {res.scheme || '—'}</span>
          <span className="badge badge-cyan">Host: {res.host || '—'}</span>
          <span className="badge badge-accent">Path: {res.path || '/'}</span>
          {res.fragment && <span className="badge badge-medium">Fragment: #{res.fragment}</span>}
        </div>

        {params.length === 0 ? (
          <div style={{ color: 'var(--text-dim)', fontSize: 13 }}>No query parameters detected.</div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Key</th>
                  <th>Value</th>
                  <th style={{ width: 60 }}></th>
                </tr>
              </thead>
              <tbody>
                {params.map((p, idx) => (
                  <tr key={idx}>
                    <td>
                      <input
                        className="input mono"
                        value={p.key}
                        onChange={(e) => {
                          const next = params.map((item, i) => (i === idx ? { ...item, key: e.target.value } : item));
                          rebuildFromParams(next);
                        }}
                      />
                    </td>
                    <td>
                      <input
                        className="input mono"
                        value={p.value}
                        onChange={(e) => {
                          const next = params.map((item, i) => (i === idx ? { ...item, value: e.target.value } : item));
                          rebuildFromParams(next);
                        }}
                      />
                    </td>
                    <td>
                      <button
                        type="button"
                        className="btn btn-sm btn-ghost"
                        onClick={() => rebuildFromParams(params.filter((_, i) => i !== idx))}
                      >
                        <Trash2 size={14} />
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <SnippetBar
        toolSlug="url"
        currentInput={input}
        currentConfig={{ mode, component }}
        onLoad={(txt, cfg) => {
          setInput(txt);
          if (cfg.mode) setMode(cfg.mode);
          if (typeof cfg.component === 'boolean') setComponent(cfg.component);
        }}
      />
    </div>
  );
}
