import React, { useCallback, useEffect, useState } from 'react';
import { Key, Copy, Check, RefreshCw } from 'lucide-react';
import SnippetBar from '../components/SnippetBar';

function randomBytes(n) {
  const arr = new Uint8Array(n);
  window.crypto.getRandomValues(arr);
  return arr;
}

function generateUuidV4() {
  const b = randomBytes(16);
  b[6] = (b[6] & 0x0f) | 0x40;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = Array.from(b, (x) => x.toString(16).padStart(2, '0'));
  return `${h.slice(0, 4).join('')}-${h.slice(4, 6).join('')}-${h.slice(6, 8).join('')}-${h.slice(8, 10).join('')}-${h.slice(10, 16).join('')}`;
}

function generateUuidV7() {
  const b = randomBytes(16);
  const ms = Date.now();
  b[0] = Math.floor(ms / 0x10000000000) & 0xff;
  b[1] = Math.floor(ms / 0x100000000) & 0xff;
  b[2] = (ms >>> 24) & 0xff;
  b[3] = (ms >>> 16) & 0xff;
  b[4] = (ms >>> 8) & 0xff;
  b[5] = ms & 0xff;
  b[6] = (b[6] & 0x0f) | 0x70;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = Array.from(b, (x) => x.toString(16).padStart(2, '0'));
  return `${h.slice(0, 4).join('')}-${h.slice(4, 6).join('')}-${h.slice(6, 8).join('')}-${h.slice(8, 10).join('')}-${h.slice(10, 16).join('')}`;
}

function generateSecret({ length, upper, lower, digits, symbols, prefix }) {
  let charset = '';
  if (lower) charset += 'abcdefghijkmnopqrstuvwxyz';
  if (upper) charset += 'ABCDEFGHJKLMNPQRSTUVWXYZ';
  if (digits) charset += '23456789';
  if (symbols) charset += '!@#$%^&*()-_=+[]{}';
  if (!charset) charset = 'abcdefghijklmnopqrstuvwxyz0123456789';

  const len = Math.max(8, Math.min(96, Number(length) || 24));
  const vals = randomBytes(len * 2);
  let out = '';
  let idx = 0;
  const limit = Math.floor(256 / charset.length) * charset.length;
  while (out.length < len) {
    if (idx >= vals.length) {
      const more = randomBytes(len);
      const byte = more[0];
      if (byte < limit) out += charset[byte % charset.length];
    } else {
      const byte = vals[idx++];
      if (byte < limit) out += charset[byte % charset.length];
    }
  }
  const entropyBits = Math.round(len * Math.log2(charset.length));
  return { secret: `${prefix || ''}${out}`, entropyBits };
}

export default function UuidPasswordTool() {
  const [uuidVersion, setUuidVersion] = useState('v4');
  const [uuidCount, setUuidCount] = useState(5);
  const [uuidUpper, setUuidUpper] = useState(false);
  const [uuidHyphens, setUuidHyphens] = useState(true);
  const [uuids, setUuids] = useState([]);

  const [pwdLen, setPwdLen] = useState(24);
  const [useUpper, setUseUpper] = useState(true);
  const [useLower, setUseLower] = useState(true);
  const [useDigits, setUseDigits] = useState(true);
  const [useSymbols, setUseSymbols] = useState(true);
  const [prefix, setPrefix] = useState('');
  const [secretState, setSecretState] = useState({ secret: '', entropyBits: 0 });
  const [copiedId, setCopiedId] = useState('');

  const regenUuids = useCallback(() => {
    const count = Math.max(1, Math.min(50, Number(uuidCount) || 5));
    const list = [];
    for (let i = 0; i < count; i += 1) {
      let id = uuidVersion === 'v7' ? generateUuidV7() : generateUuidV4();
      if (!uuidHyphens) id = id.replace(/-/g, '');
      if (uuidUpper) id = id.toUpperCase();
      list.push(id);
    }
    setUuids(list);
  }, [uuidVersion, uuidCount, uuidUpper, uuidHyphens]);

  const regenSecret = useCallback(() => {
    setSecretState(
      generateSecret({
        length: pwdLen,
        upper: useUpper,
        lower: useLower,
        digits: useDigits,
        symbols: useSymbols,
        prefix,
      })
    );
  }, [pwdLen, useUpper, useLower, useDigits, useSymbols, prefix]);

  useEffect(() => {
    regenUuids();
  }, [regenUuids]);

  useEffect(() => {
    regenSecret();
  }, [regenSecret]);

  const copyText = async (tag, val) => {
    await navigator.clipboard.writeText(val);
    setCopiedId(tag);
    setTimeout(() => setCopiedId(''), 1400);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Key size={18} color="#f59e0b" /> UUID &amp; Password / API Key Generator
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Generate cryptographic UUID v4 / time-ordered UUID v7 batches and high-entropy secrets locally.
          </div>
        </div>
      </div>

      <div className="split-2">
        {/* UUID Panel */}
        <div className="panel" style={{ padding: 14, display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <strong style={{ fontSize: 14.5 }}>Bulk UUID Generator</strong>
            <div className="toolbar-group">
              <div className="segmented">
                <button type="button" className={`seg-btn ${uuidVersion === 'v4' ? 'active' : ''}`} onClick={() => setUuidVersion('v4')}>
                  UUID v4
                </button>
                <button type="button" className={`seg-btn ${uuidVersion === 'v7' ? 'active' : ''}`} onClick={() => setUuidVersion('v7')}>
                  UUID v7 (Sorted)
                </button>
              </div>
              <button type="button" className="btn btn-primary btn-sm" onClick={regenUuids}>
                <RefreshCw size={13} /> Regenerate
              </button>
            </div>
          </div>

          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'center' }}>
            <label style={{ fontSize: 12, fontWeight: 700 }}>
              Count:
              <input
                type="number"
                min={1}
                max={50}
                className="input"
                style={{ width: 72, marginLeft: 8 }}
                value={uuidCount}
                onChange={(e) => setUuidCount(e.target.value)}
              />
            </label>
            <button
              type="button"
              className={`btn btn-sm ${uuidHyphens ? 'btn-primary' : ''}`}
              onClick={() => setUuidHyphens((v) => !v)}
            >
              Hyphens
            </button>
            <button
              type="button"
              className={`btn btn-sm ${uuidUpper ? 'btn-primary' : ''}`}
              onClick={() => setUuidUpper((v) => !v)}
            >
              Uppercase
            </button>
            <button type="button" className="btn btn-sm" onClick={() => copyText('uuids', uuids.join('\n'))}>
              {copiedId === 'uuids' ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
              {copiedId === 'uuids' ? 'Copied All' : 'Copy All'}
            </button>
          </div>

          <textarea className="textarea mono" rows={10} readOnly value={uuids.join('\n')} />
        </div>

        {/* Password / API Key Panel */}
        <div className="panel" style={{ padding: 14, display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <strong style={{ fontSize: 14.5 }}>Password &amp; API Token Generator</strong>
            <button type="button" className="btn btn-primary btn-sm" onClick={regenSecret}>
              <RefreshCw size={13} /> New Secret
            </button>
          </div>

          <div
            className="card-flat"
            style={{
              padding: 12,
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              gap: 10,
              background: 'var(--bg-subtle)',
            }}
          >
            <code className="mono" style={{ fontSize: 13.5, overflowWrap: 'anywhere', fontWeight: 600 }}>
              {secretState.secret}
            </code>
            <button type="button" className="btn btn-sm" onClick={() => copyText('secret', secretState.secret)}>
              {copiedId === 'secret' ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
              {copiedId === 'secret' ? 'Copied' : 'Copy'}
            </button>
          </div>

          <div className="stat-row" style={{ marginBottom: 0 }}>
            <span className="stat-chip">
              Entropy: <strong style={{ color: secretState.entropyBits >= 90 ? 'var(--green)' : 'var(--amber)' }}>{secretState.entropyBits} bits</strong>
            </span>
            <span className="stat-chip">
              Strength:{' '}
              <strong>
                {secretState.entropyBits >= 110 ? 'Very Strong' : secretState.entropyBits >= 75 ? 'Strong' : 'Moderate'}
              </strong>
            </span>
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <label style={{ fontSize: 12.5, fontWeight: 700 }}>
              Random Length: {pwdLen} characters
              <input
                type="range"
                min={8}
                max={64}
                value={pwdLen}
                onChange={(e) => setPwdLen(Number(e.target.value))}
                style={{ width: '100%', marginTop: 4 }}
              />
            </label>

            <div>
              <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 4 }}>
                Optional API Prefix (e.g. sk_live_ or dny_)
              </label>
              <input
                className="input mono"
                value={prefix}
                onChange={(e) => setPrefix(e.target.value)}
                placeholder="Optional prefix..."
              />
            </div>

            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              <button type="button" className={`btn btn-sm ${useUpper ? 'btn-primary' : ''}`} onClick={() => setUseUpper((v) => !v)}>
                A-Z
              </button>
              <button type="button" className={`btn btn-sm ${useLower ? 'btn-primary' : ''}`} onClick={() => setUseLower((v) => !v)}>
                a-z
              </button>
              <button type="button" className={`btn btn-sm ${useDigits ? 'btn-primary' : ''}`} onClick={() => setUseDigits((v) => !v)}>
                0-9
              </button>
              <button type="button" className={`btn btn-sm ${useSymbols ? 'btn-primary' : ''}`} onClick={() => setUseSymbols((v) => !v)}>
                Symbols
              </button>
            </div>
          </div>
        </div>
      </div>

      <SnippetBar
        toolSlug="uuid-password"
        currentInput={secretState.secret}
        currentConfig={{ uuidVersion, uuidCount, pwdLen, prefix }}
        onLoad={(_, cfg) => {
          if (cfg.uuidVersion) setUuidVersion(cfg.uuidVersion);
          if (cfg.uuidCount) setUuidCount(cfg.uuidCount);
          if (cfg.pwdLen) setPwdLen(cfg.pwdLen);
          if (typeof cfg.prefix === 'string') setPrefix(cfg.prefix);
        }}
      />
    </div>
  );
}
