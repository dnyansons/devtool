import React, { useEffect, useState } from 'react';
import { KeyRound, ShieldCheck, ShieldAlert, Clock, Copy, Check } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

// Sample HS256 JWT signed with secret "Dnyansons-secret"
const SAMPLE_JWT =
  'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c3JfOTQyMSIsIm5hbWUiOiJEYW5hIERldiIsInJvbGUiOiJzZW5pb3JfZ29fZW5naW5lZXIiLCJpc3MiOiJkZXZmb3JnZS5pbyIsImlhdCI6MTc5NjEzMDAwMCwiZXhwIjoxODk2MTMwMDAwfQ.9e5v4gK1V3wH7rN0uF5Q7G6W8Q2j5M2hN5t8pA7vZ1Q';

export default function JwtTool() {
  const [token, setToken] = useState(SAMPLE_JWT);
  const [secret, setSecret] = useState('');
  const [res, setRes] = useState(null);
  const [copiedPart, setCopiedPart] = useState('');

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await api.jwtTool({ token, secret });
        setRes(data);
      } catch (e) {
        setRes({ error: e.message });
      }
    }, 150);
    return () => clearTimeout(t);
  }, [token, secret]);

  const segments = token.trim().split('.');

  const copyText = (key, text) => {
    navigator.clipboard?.writeText(text || '');
    setCopiedPart(key);
    setTimeout(() => setCopiedPart(''), 1400);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 10 }}>
            <KeyRound size={22} color="#8b5cf6" /> JWT Decoder & Inspector
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Decode JSON Web Token headers and claims, check expiration timestamps, and verify HMAC signatures.
          </div>
        </div>
        <div className="toolbar-group">
          <button type="button" className="btn btn-sm" onClick={() => setToken(SAMPLE_JWT)}>
            Load Sample JWT
          </button>
          <button type="button" className="btn btn-sm btn-ghost" onClick={() => setToken('')}>
            Clear
          </button>
        </div>
      </div>

      <div className="split-2" style={{ marginBottom: 16 }}>
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>Encoded Token</strong>
            {res?.algorithm && <span className="badge badge-accent">{res.algorithm}</span>}
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 150 }}
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="Paste header.payload.signature JWT here..."
            spellCheck={false}
          />
          {segments.length === 3 && (
            <div
              className="mono"
              style={{
                marginTop: 10,
                padding: 10,
                borderRadius: 9,
                background: 'var(--code-bg)',
                fontSize: 11.5,
                wordBreak: 'break-all',
              }}
            >
              <span className="jwt-segment-header">{segments[0]}</span>
              <span style={{ color: '#64748b' }}>.</span>
              <span className="jwt-segment-payload">{segments[1]}</span>
              <span style={{ color: '#64748b' }}>.</span>
              <span className="jwt-segment-sig">{segments[2]}</span>
            </div>
          )}
        </div>

        <div className="card-flat" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <strong style={{ fontSize: 13 }}>HMAC Signature Verification (Optional)</strong>
          <input
            className="input mono"
            value={secret}
            onChange={(e) => setSecret(e.target.value)}
            placeholder="Enter HS256 / HS384 / HS512 secret to verify..."
          />

          {res?.error && <div className="alert alert-err">{res.error}</div>}

          {res?.expiry_note && (
            <div className={`alert ${res.expired ? 'alert-err' : 'alert-ok'}`}>
              <Clock size={16} />
              <span>{res.expiry_note}</span>
            </div>
          )}

          {res?.signature_valid !== undefined && res?.signature_valid !== null && (
            <div className={`alert ${res.signature_valid ? 'alert-ok' : 'alert-err'}`}>
              {res.signature_valid ? <ShieldCheck size={17} /> : <ShieldAlert size={17} />}
              <strong>{res.signature_valid ? 'Signature Verified' : 'Invalid Signature for Provided Secret'}</strong>
            </div>
          )}

          {res?.claims?.length > 0 && (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Claim</th>
                    <th>Value</th>
                    <th>Meaning</th>
                  </tr>
                </thead>
                <tbody>
                  {res.claims.map((c) => (
                    <tr key={c.key}>
                      <td className="mono" style={{ fontWeight: 700, color: 'var(--accent-hover)' }}>{c.key}</td>
                      <td className="mono">{c.value}</td>
                      <td style={{ color: 'var(--text-muted)' }}>{c.note}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {res?.valid_format && (
        <div className="split-2">
          <div className="card-flat">
            <div className="toolbar" style={{ marginBottom: 8 }}>
              <strong style={{ fontSize: 13, color: '#fb7185' }}>HEADER (Algorithm & Token Type)</strong>
              <button type="button" className="btn btn-sm" onClick={() => copyText('hdr', res.header_pretty)}>
                {copiedPart === 'hdr' ? <Check size={13} color="var(--green)" /> : <Copy size={13} />} Copy
              </button>
            </div>
            <pre className="code-panel mono">{res.header_pretty}</pre>
          </div>

          <div className="card-flat">
            <div className="toolbar" style={{ marginBottom: 8 }}>
              <strong style={{ fontSize: 13, color: '#a78bfa' }}>PAYLOAD (Claims & Data)</strong>
              <button type="button" className="btn btn-sm" onClick={() => copyText('pay', res.payload_pretty)}>
                {copiedPart === 'pay' ? <Check size={13} color="var(--green)" /> : <Copy size={13} />} Copy
              </button>
            </div>
            <pre className="code-panel mono">{res.payload_pretty}</pre>
          </div>
        </div>
      )}

      <SnippetBar
        toolSlug="jwt"
        currentInput={token}
        onLoad={(txt) => setToken(txt)}
      />
    </div>
  );
}
