import React, { useMemo, useState } from 'react'
import qrcode from 'qrcode-generator'
import { Copy, Check, ExternalLink, Smartphone } from 'lucide-react'
import { formatINR } from '../api/client'

export function buildUpiUri({ upiId, salonName, amount, note }) {
  const pa = (upiId || '').trim()
  if (!pa) return ''
  const params = new URLSearchParams()
  params.set('pa', pa)
  if (salonName) params.set('pn', salonName.trim())
  const num = Number(amount || 0)
  if (num > 0) {
    params.set('am', num.toFixed(2))
  }
  params.set('cu', 'INR')
  if (note) params.set('tn', note.trim())
  return `upi://pay?${params.toString()}`
}

export default function UpiQrBox({ upiId, salonName, amount, note, size = 210, compact = false }) {
  const [copied, setCopied] = useState(false)
  const uri = useMemo(() => buildUpiUri({ upiId, salonName, amount, note }), [upiId, salonName, amount, note])

  const matrix = useMemo(() => {
    if (!uri) return null
    const qr = qrcode(0, 'M')
    qr.addData(uri)
    qr.make()
    const count = qr.getModuleCount()
    const rects = []
    for (let r = 0; r < count; r++) {
      for (let c = 0; c < count; c++) {
        if (qr.isDark(r, c)) {
          rects.push({ r, c })
        }
      }
    }
    return { count, rects }
  }, [uri])

  if (!uri || !matrix) {
    return (
      <div
        style={{
          padding: 16,
          borderRadius: 12,
          border: '1px dashed var(--border)',
          background: 'var(--surface-alt)',
          textAlign: 'center',
          fontSize: 13,
          color: 'var(--ink-muted)',
        }}
      >
        Enter your salon&apos;s UPI ID (e.g. <code>salon@okaxis</code>) to generate a scannable payment QR code.
      </div>
    )
  }

  const copyLink = () => {
    if (navigator.clipboard) navigator.clipboard.writeText(uri).catch(() => {})
    setCopied(true)
    setTimeout(() => setCopied(false), 1800)
  }

  const pad = 2
  const viewSize = matrix.count + pad * 2

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        gap: compact ? 8 : 12,
        padding: compact ? 12 : 18,
        borderRadius: 14,
        border: '1px solid var(--border)',
        background: '#ffffff',
        textAlign: 'center',
      }}
    >
      <div
        style={{
          padding: compact ? 8 : 12,
          borderRadius: 12,
          border: '1px solid #ede5da',
          background: '#ffffff',
          boxShadow: '0 4px 16px rgba(30,23,20,0.06)',
        }}
      >
        <svg
          width={size}
          height={size}
          viewBox={`0 0 ${viewSize} ${viewSize}`}
          role="img"
          aria-label={`UPI Payment QR for ${formatINR(amount)}`}
          style={{ display: 'block', shapeRendering: 'crispEdges' }}
        >
          <rect x="0" y="0" width={viewSize} height={viewSize} fill="#ffffff" />
          {matrix.rects.map((cell, idx) => (
            <rect key={idx} x={cell.c + pad} y={cell.r + pad} width={1} height={1} fill="#1e1714" />
          ))}
        </svg>
      </div>

      <div>
        <div className="tabular" style={{ fontSize: compact ? 16 : 22, fontWeight: 700, color: 'var(--ink)' }}>
          Pay {formatINR(amount)}
        </div>
        <div style={{ fontSize: 12.5, color: 'var(--ink-muted)', marginTop: 2 }}>
          UPI ID: <code style={{ color: 'var(--ink)', fontWeight: 600 }}>{upiId}</code>
        </div>
        {!compact && (
          <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 4, display: 'inline-flex', alignItems: 'center', gap: 5 }}>
            <Smartphone size={13} /> Scan with GPay, PhonePe, Paytm, or BHIM
          </div>
        )}
      </div>

      {!compact && (
        <div className="no-print" style={{ display: 'flex', gap: 8, flexWrap: 'wrap', justifyContent: 'center' }}>
          <button type="button" className="btn btn-secondary btn-sm" onClick={copyLink}>
            {copied ? <Check size={13} /> : <Copy size={13} />}
            {copied ? 'Copied UPI Link' : 'Copy UPI Link'}
          </button>
          <a href={uri} className="btn btn-secondary btn-sm" style={{ textDecoration: 'none' }}>
            <ExternalLink size={13} /> Open UPI App
          </a>
        </div>
      )}
    </div>
  )
}
