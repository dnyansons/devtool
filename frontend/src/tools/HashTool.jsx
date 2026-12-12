import React, { useEffect, useState } from 'react';
import { Hash, Copy, Check, CheckCircle2, AlertTriangle } from 'lucide-react';
import SnippetBar from '../components/SnippetBar';

const SAMPLE_TEXT = 'dnyansons-webhook-payload:order_10492:2499.00:INR';

// Pure-JS RFC 1321 MD5 digest returning hex bytes
function md5Bytes(str) {
  const bytes = new TextEncoder().encode(str);
  const words = [];
  for (let i = 0; i < bytes.length; i += 1) {
    words[i >> 2] |= bytes[i] << ((i % 4) * 8);
  }
  const bitLen = bytes.length * 8;
  words[bitLen >> 5] |= 0x80 << (bitLen % 32);
  words[(((bitLen + 64) >>> 9) << 4) + 14] = bitLen & 0xffffffff;
  words[(((bitLen + 64) >>> 9) << 4) + 15] = Math.floor(bitLen / 0x100000000);

  let a = 0x67452301;
  let b = 0xefcdab89;
  let c = 0x98badcfe;
  let d = 0x10325476;

  const s = [
    7, 12, 17, 22, 7, 12, 17, 22, 7, 12, 17, 22, 7, 12, 17, 22,
    5, 9, 14, 20, 5, 9, 14, 20, 5, 9, 14, 20, 5, 9, 14, 20,
    4, 11, 16, 23, 4, 11, 16, 23, 4, 11, 16, 23, 4, 11, 16, 23,
    6, 10, 15, 21, 6, 10, 15, 21, 6, 10, 15, 21, 6, 10, 15, 21,
  ];
  const k = Array.from({ length: 64 }, (_, idx) => Math.floor(Math.abs(Math.sin(idx + 1)) * 0x100000000) >>> 0);
  const rotl = (x, n) => (x << n) | (x >>> (32 - n));

  for (let i = 0; i < words.length; i += 16) {
    let aa = a;
    let bb = b;
    let cc = c;
    let dd = d;
    for (let j = 0; j < 64; j += 1) {
      let f;
      let g;
      if (j < 16) {
        f = (bb & cc) | (~bb & dd);
        g = j;
      } else if (j < 32) {
        f = (dd & bb) | (~dd & cc);
        g = (5 * j + 1) % 16;
      } else if (j < 48) {
        f = bb ^ cc ^ dd;
        g = (3 * j + 5) % 16;
      } else {
        f = cc ^ (bb | ~dd);
        g = (7 * j) % 16;
      }
      const temp = dd;
      dd = cc;
      cc = bb;
      const sum = (aa + f + k[j] + (words[i + g] | 0)) | 0;
      bb = (bb + rotl(sum, s[j])) | 0;
      aa = temp;
    }
    a = (a + aa) | 0;
    b = (b + bb) | 0;
    c = (c + cc) | 0;
    d = (d + dd) | 0;
  }

  const out = new Uint8Array(16);
  [a, b, c, d].forEach((word, wIdx) => {
    out[wIdx * 4] = word & 0xff;
    out[wIdx * 4 + 1] = (word >>> 8) & 0xff;
    out[wIdx * 4 + 2] = (word >>> 16) & 0xff;
    out[wIdx * 4 + 3] = (word >>> 24) & 0xff;
  });
  return out;
}

function formatDigest(bytes, upper = false, base64 = false) {
  if (base64) {
    let bin = '';
    bytes.forEach((b) => {
      bin += String.fromCharCode(b);
    });
    return btoa(bin);
  }
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  return upper ? hex.toUpperCase() : hex;
}

const SHA_ALGOS = ['SHA-1', 'SHA-256', 'SHA-384', 'SHA-512'];

export default function HashTool() {
  const [input, setInput] = useState(SAMPLE_TEXT);
  const [hmacSecret, setHmacSecret] = useState('');
  const [uppercase, setUppercase] = useState(false);
  const [asBase64, setAsBase64] = useState(false);
  const [expected, setExpected] = useState('');
  const [digests, setDigests] = useState({});
  const [copiedAlgo, setCopiedAlgo] = useState('');

  useEffect(() => {
    let active = true;
    async function computeAll() {
      const enc = new TextEncoder();
      const dataBytes = enc.encode(input);
      const next = {};

      if (!hmacSecret) {
        next.MD5 = formatDigest(md5Bytes(input), uppercase, asBase64);
      }

      if (window.crypto && window.crypto.subtle) {
        for (const algo of SHA_ALGOS) {
          try {
            let buf;
            if (hmacSecret) {
              const key = await window.crypto.subtle.importKey(
                'raw',
                enc.encode(hmacSecret),
                { name: 'HMAC', hash: algo },
                false,
                ['sign']
              );
              buf = await window.crypto.subtle.sign('HMAC', key, dataBytes);
            } else {
              buf = await window.crypto.subtle.digest(algo, dataBytes);
            }
            next[algo] = formatDigest(new Uint8Array(buf), uppercase, asBase64);
          } catch {
            next[algo] = 'Unavailable in this context';
          }
        }
      }

      if (active) setDigests(next);
    }
    computeAll();
    return () => {
      active = false;
    };
  }, [input, hmacSecret, uppercase, asBase64]);

  const matchedAlgo = expected.trim()
    ? Object.entries(digests).find(([, val]) => val.toLowerCase() === expected.trim().toLowerCase())?.[0]
    : null;

  const copyDigest = async (algo, val) => {
    await navigator.clipboard.writeText(val);
    setCopiedAlgo(algo);
    setTimeout(() => setCopiedAlgo(''), 1400);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Hash size={18} color="#10b981" /> Hash &amp; HMAC Generator
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Compute MD5, SHA-1, SHA-256, SHA-384, and SHA-512 hashes or HMAC signatures locally via Web Crypto.
          </div>
        </div>

        <div className="toolbar-group">
          <button
            type="button"
            className={`btn btn-sm ${asBase64 ? 'btn-primary' : ''}`}
            onClick={() => setAsBase64((v) => !v)}
          >
            {asBase64 ? 'Base64 Output' : 'Hex Output'}
          </button>
          {!asBase64 && (
            <button
              type="button"
              className={`btn btn-sm ${uppercase ? 'btn-primary' : ''}`}
              onClick={() => setUppercase((v) => !v)}
            >
              Uppercase
            </button>
          )}
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => {
              setInput(SAMPLE_TEXT);
              setHmacSecret('whsec_dnyansons_demo');
            }}
          >
            Sample HMAC
          </button>
        </div>
      </div>

      <div className="split-2" style={{ marginBottom: 16 }}>
        <div className="panel">
          <div className="panel-header">
            <span className="panel-title">Input Payload</span>
            <button type="button" className="btn btn-sm btn-ghost" onClick={() => setInput('')}>
              Clear
            </button>
          </div>
          <textarea
            className="textarea"
            rows={7}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Enter string or webhook payload to hash..."
          />
        </div>

        <div className="panel" style={{ padding: 14, display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div>
            <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
              Optional HMAC Secret Key (leave blank for raw hashes)
            </label>
            <input
              className="input mono"
              value={hmacSecret}
              onChange={(e) => setHmacSecret(e.target.value)}
              placeholder="e.g. whsec_your_secret_key"
            />
          </div>

          <div>
            <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
              Compare Against Expected Hash / Signature
            </label>
            <input
              className="input mono"
              value={expected}
              onChange={(e) => setExpected(e.target.value)}
              placeholder="Paste digest to check match..."
            />
          </div>

          {expected.trim() && (
            <div className={`alert ${matchedAlgo ? 'alert-ok' : 'alert-err'}`}>
              {matchedAlgo ? (
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <CheckCircle2 size={15} /> Matches <strong>{hmacSecret ? `HMAC-${matchedAlgo}` : matchedAlgo}</strong>
                </span>
              ) : (
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <AlertTriangle size={15} /> Does not match any computed digest
                </span>
              )}
            </div>
          )}
        </div>
      </div>

      <div className="panel" style={{ padding: 14, display: 'flex', flexDirection: 'column', gap: 10 }}>
        {Object.entries(digests).map(([algo, val]) => (
          <div
            key={algo}
            className="card-flat"
            style={{
              padding: '10px 12px',
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              gap: 10,
              flexWrap: 'wrap',
            }}
          >
            <div style={{ minWidth: 0, flex: '1 1 320px' }}>
              <div style={{ fontSize: 11.5, fontWeight: 700, color: 'var(--text-dim)', marginBottom: 3 }}>
                {hmacSecret ? `HMAC-${algo}` : algo}
              </div>
              <div className="mono" style={{ fontSize: 12.5, overflowWrap: 'anywhere', color: 'var(--text)' }}>
                {val}
              </div>
            </div>
            <button type="button" className="btn btn-sm" onClick={() => copyDigest(algo, val)}>
              {copiedAlgo === algo ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
              {copiedAlgo === algo ? 'Copied' : 'Copy'}
            </button>
          </div>
        ))}
      </div>

      <SnippetBar
        toolSlug="hash"
        currentInput={input}
        currentConfig={{ hmacSecret, uppercase, asBase64 }}
        onLoad={(val, cfg) => {
          setInput(val);
          if (typeof cfg.hmacSecret === 'string') setHmacSecret(cfg.hmacSecret);
          if (typeof cfg.uppercase === 'boolean') setUppercase(cfg.uppercase);
          if (typeof cfg.asBase64 === 'boolean') setAsBase64(cfg.asBase64);
        }}
      />
    </div>
  );
}
