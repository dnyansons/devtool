import React, { useEffect, useState } from 'react';
import { Binary, ArrowLeftRight, Copy, Check, Upload } from 'lucide-react';
import { api } from '../api/client';
import SnippetBar from '../components/SnippetBar';

export default function Base64Tool() {
  const [mode, setMode] = useState('encode');
  const [input, setInput] = useState('Dnyansons: Go + MySQL + React Developer Workspace!');
  const [urlSafe, setUrlSafe] = useState(false);
  const [noPad, setNoPad] = useState(false);
  const [res, setRes] = useState({ output: '', hex: '', bytes: 0, error: '' });
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    const t = setTimeout(async () => {
      try {
        const data = await api.base64Tool({ input, mode, url_safe: urlSafe, no_pad: noPad });
        setRes(data);
      } catch (e) {
        setRes({ output: '', hex: '', bytes: 0, error: e.message });
      }
    }, 120);
    return () => clearTimeout(t);
  }, [input, mode, urlSafe, noPad]);

  const swap = () => {
    if (!res.output) return;
    setInput(res.output);
    setMode((m) => (m === 'encode' ? 'decode' : 'encode'));
  };

  const handleFile = (e) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = () => {
      const b64 = String(reader.result || '').split(',')[1] || '';
      setMode('decode');
      setInput(b64);
    };
    reader.readAsDataURL(file);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 10 }}>
            <Binary size={22} color="#06b6d4" /> Base64 Encoder / Decoder
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Encode or decode UTF-8 text and URL-safe Base64 payloads with live hex byte preview.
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
          <button type="button" className={`btn btn-sm ${urlSafe ? 'btn-primary' : ''}`} onClick={() => setUrlSafe((v) => !v)}>
            URL-Safe (-_)
          </button>
          <button type="button" className={`btn btn-sm ${noPad ? 'btn-primary' : ''}`} onClick={() => setNoPad((v) => !v)}>
            No Padding (=)
          </button>
          <button type="button" className="btn btn-sm" onClick={swap}>
            <ArrowLeftRight size={14} /> Swap
          </button>
          <label className="btn btn-sm" style={{ cursor: 'pointer' }}>
            <Upload size={14} /> File
            <input type="file" hidden onChange={handleFile} />
          </label>
        </div>
      </div>

      {res.error && (
        <div className="alert alert-err" style={{ marginBottom: 14 }}>
          <span>{res.error}</span>
        </div>
      )}

      <div className="split-2">
        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>{mode === 'encode' ? 'Plain Text Input' : 'Base64 Input'}</strong>
            <span style={{ fontSize: 12, color: 'var(--text-dim)' }}>{input.length} chars</span>
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 280 }}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            spellCheck={false}
          />
        </div>

        <div className="card-flat">
          <div className="toolbar" style={{ marginBottom: 8 }}>
            <strong style={{ fontSize: 13 }}>{mode === 'encode' ? 'Base64 Output' : 'Decoded Output'}</strong>
            <div className="toolbar-group">
              <span style={{ fontSize: 12, color: 'var(--text-dim)' }}>{res.bytes || 0} bytes</span>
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
          </div>
          <textarea
            className="textarea mono"
            style={{ minHeight: 280 }}
            value={res.output || ''}
            readOnly
          />
        </div>
      </div>

      {res.hex && (
        <div className="card-flat" style={{ marginTop: 14 }}>
          <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 6 }}>
            HEXADECIMAL REPRESENTATION
          </div>
          <div className="mono" style={{ fontSize: 12, color: 'var(--cyan)', wordBreak: 'break-all' }}>
            {res.hex.match(/.{1,2}/g)?.join(' ')}
          </div>
        </div>
      )}

      <SnippetBar
        toolSlug="base64"
        currentInput={input}
        currentConfig={{ mode, urlSafe, noPad }}
        onLoad={(txt, cfg) => {
          setInput(txt);
          if (cfg.mode) setMode(cfg.mode);
          if (typeof cfg.urlSafe === 'boolean') setUrlSafe(cfg.urlSafe);
          if (typeof cfg.noPad === 'boolean') setNoPad(cfg.noPad);
        }}
      />
    </div>
  );
}
