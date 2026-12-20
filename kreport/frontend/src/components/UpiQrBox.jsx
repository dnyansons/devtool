import React, { useMemo } from 'react'
import qrcode from 'qrcode-generator'
import { formatINR } from '../api/client'

export default function UpiQrBox({ upiId, centerName, amount, note, size = 128 }) {
  const upiUri = useMemo(() => {
    if (!upiId || Number(amount || 0) <= 0) return ''
    const params = new URLSearchParams({
      pa: upiId,
      pn: centerName || 'KReport Service Kendra',
      am: Number(amount).toFixed(2),
      cu: 'INR',
    })
    if (note) params.set('tn', note)
    return `upi://pay?${params.toString()}`
  }, [upiId, centerName, amount, note])

  const svgMarkup = useMemo(() => {
    if (!upiUri) return ''
    const qr = qrcode(0, 'M')
    qr.addData(upiUri)
    qr.make()
    return qr.createSvgTag({ cellSize: 3, margin: 2 })
  }, [upiUri])

  if (!upiUri || !svgMarkup) return null

  return (
    <div style={{ border: '1px solid var(--border)', borderRadius: 10, padding: 10, background: '#fff', textAlign: 'center', width: size + 24 }}>
      <div style={{ fontSize: 11, fontWeight: 700, color: 'var(--ink-muted)', marginBottom: 6 }}>SCAN TO PAY UPI</div>
      <div
        style={{ width: size, height: size, margin: '0 auto' }}
        dangerouslySetInnerHTML={{ __html: svgMarkup }}
      />
      <div className="tabular" style={{ fontSize: 12, fontWeight: 700, marginTop: 6 }}>{formatINR(amount)}</div>
      <div className="mono" style={{ fontSize: 10.5, color: 'var(--ink-muted)', wordBreak: 'break-all' }}>{upiId}</div>
    </div>
  )
}
