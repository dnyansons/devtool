import React, { useEffect, useMemo, useState } from 'react';
import { Regex, AlertTriangle } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

const REGEX_PRESETS = [
  { label: 'Email', pattern: `([a-zA-Z0-9._%+-]+)@([a-zA-Z0-9.-]+\\.[a-zA-Z]{2,})`, text: 'Reach us at ops@Dnyansons.io or support@acme-corp.co.uk!' },
  { label: 'IPv4', pattern: `\\b(?:\\d{1,3}\\.){3}\\d{1,3}\\b`, text: 'Primary: 192.168.1.42, Gateway: 10.0.0.1, Invalid: 999' },
  { label: 'ISO Date', pattern: `(\\d{4})-(\\d{2})-(\\d{2})`, text: 'Deployed on 2026-12-01, next audit 2027-01-15.' },
  { label: 'SemVer', pattern: `v?(\\d+)\\.(\\d+)\\.(\\d+)(?:-([0-9A-Za-z-]+))?`, text: 'Release v1.27.4 and beta 2.0.0-rc1' },
];

export default function RegexTool() {
  const [pattern, setPattern] = useState(REGEX_PRESETS[0].pattern);
  const [flags, setFlags] = useState('gi');
  const [text, setText] = useState(REGEX_PRESETS[0].text);
  const [replacement, setReplacement] = useState('$1 [at] $2');
  const [res, setRes] = useState({ valid: true, match_count: 0, matches: [], replaced: '' });

  const toggleFlag = (f) => {
    setFlags((prev) => (prev.includes(f) ? prev.replace(f, '') : prev + f));
  };

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await api.regexTool({ pattern, flags, text, replacement });
        setRes(data);
      } catch (e) {
        setRes({ valid: false, error: e.message, matches: [] });
      }
    }, 120);
    return () => clearTimeout(t);
  }, [pattern, flags, text, replacement]);

  const highlighted = useMemo(() => {
    if (!res.valid || !res.matches?.length) return text;
    const nodes = [];
    let cursor = 0;
    res.matches.forEach((m, idx) => {
      if (m.start > cursor) {
        nodes.push(text.slice(cursor, m.start));
      }
      nodes.push(
        <mark key={idx} className={idx % 2 === 0 ? 'regex-hit-0' : 'regex-hit-1'} style={{ color: '#fff' }}>
          {text.slice(m.start, m.end)}
        </mark>
      );
      cursor = m.end;
    });
    if (cursor < text.length) nodes.push(text.slice(cursor));
    return nodes;
  }, [text, res]);

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Regex size={18} color="#14b8a6" /> Regex Tester & Capture Inspector
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Test Go/RE2 regular expressions with live match highlights, capture groups, and replacement preview.
          </div>
        </div>

        <div className="toolbar-group">
          {REGEX_PRESETS.map((p) => (
            <button
              key={p.label}
              type="button"
              className="btn btn-sm"
              onClick={() => {
                setPattern(p.pattern);
                setText(p.text);
              }}
            >
              {p.label}
            </button>
          ))}
        </div>
      </div>

      <div className="card-flat" style={{ marginBottom: 16 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, alignItems: 'center' }}>
          <div style={{ flex: '1 1 200px', minWidth: 0, display: 'flex', alignItems: 'center', gap: 6 }}>
            <span className="mono" style={{ color: 'var(--text-dim)', fontSize: 16 }}>/</span>
            <input
              className="input mono"
              value={pattern}
              onChange={(e) => setPattern(e.target.value)}
              placeholder="Regular expression..."
            />
            <span className="mono" style={{ color: 'var(--text-dim)', fontSize: 16 }}>/{flags}</span>
          </div>

          <div className="toolbar-group">
            {[
              { k: 'g', label: 'g (global)' },
              { k: 'i', label: 'i (ignore case)' },
              { k: 'm', label: 'm (multiline)' },
              { k: 's', label: 's (dotall)' },
            ].map((fl) => (
              <button
                key={fl.k}
                type="button"
                className={`btn btn-sm ${flags.includes(fl.k) ? 'btn-primary' : ''}`}
                onClick={() => toggleFlag(fl.k)}
              >
                {fl.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {!res.valid && res.error && (
        <div className="alert alert-err" style={{ marginBottom: 14 }}>
          <AlertTriangle size={16} />
          <span>{res.error}</span>
        </div>
      )}

      <div className="split-2">
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Test String</strong>
            <span className="badge badge-cyan">{res.match_count || 0} matches</span>
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 150, marginBottom: 12 }}
            value={text}
            onChange={(e) => setText(e.target.value)}
            spellCheck={false}
          />
          <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 6 }}>
            LIVE HIGHLIGHTED MATCHES
          </div>
          <div className="regex-highlight-box mono">{highlighted}</div>
        </div>

        <div className="card-flat" style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div>
            <div style={{ fontSize: 13, fontWeight: 700, marginBottom: 6 }}>Replace Preview (optional)</div>
            <input
              className="input mono"
              value={replacement}
              onChange={(e) => setReplacement(e.target.value)}
              placeholder="Replacement e.g. $1-$2"
            />
            {replacement && res.valid && (
              <pre className="code-panel mono" style={{ marginTop: 8 }}>
                {res.replaced}
              </pre>
            )}
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 700, marginBottom: 6 }}>Match & Capture Groups</div>
            {!res.matches?.length ? (
              <div style={{ fontSize: 13, color: 'var(--text-dim)' }}>No matches found.</div>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>#</th>
                      <th>Range</th>
                      <th>Full Match</th>
                      <th>Groups</th>
                    </tr>
                  </thead>
                  <tbody>
                    {res.matches.map((m) => (
                      <tr key={m.index}>
                        <td>{m.index}</td>
                        <td className="mono">{m.start}..{m.end}</td>
                        <td className="mono" style={{ color: 'var(--cyan)' }}>{m.value}</td>
                        <td className="mono">
                          {m.groups?.length ? m.groups.map((g, gi) => `$${gi + 1}="${g}"`).join(', ') : '—'}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      </div>

      <SnippetBar
        toolSlug="regex"
        currentInput={pattern}
        currentConfig={{ flags, text, replacement }}
        onLoad={(txt, cfg) => {
          setPattern(txt);
          if (cfg.flags !== undefined) setFlags(cfg.flags);
          if (cfg.text !== undefined) setText(cfg.text);
          if (cfg.replacement !== undefined) setReplacement(cfg.replacement);
        }}
      />
    </div>
  );
}
