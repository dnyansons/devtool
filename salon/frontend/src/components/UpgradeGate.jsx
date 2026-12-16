import React from 'react'
import { Lock, Sparkles, AlertTriangle } from 'lucide-react'

export default function UpgradeGate({ expired = false, moduleName = '', requiredPlan = 'standard', onGoToBilling }) {
  if (expired) {
    return (
      <div className="card" style={{ maxWidth: 640, margin: '36px auto', textAlign: 'center', padding: '36px 28px' }}>
        <div
          style={{
            width: 56,
            height: 56,
            borderRadius: '50%',
            background: 'var(--danger-soft)',
            color: 'var(--danger)',
            display: 'grid',
            placeItems: 'center',
            margin: '0 auto 14px',
          }}
        >
          <AlertTriangle size={26} />
        </div>
        <h2 className="font-serif" style={{ margin: 0, fontSize: 30 }}>
          Your 7-Day Free Trial Has Ended
        </h2>
        <p style={{ color: 'var(--ink-muted)', margin: '10px auto 22px', maxWidth: 480, fontSize: 14.5, lineHeight: 1.55 }}>
          DnyansonsDesk offers a 7-day free trial rather than unlimited free usage. Subscribe to Basic (₹499/mo), Standard (₹749/mo), or Premium (₹1,499/mo) to restore full access to your salon data.
        </p>
        <button type="button" className="btn btn-primary" onClick={onGoToBilling}>
          Choose a Subscription Plan
        </button>
      </div>
    )
  }

  const planLabel = requiredPlan === 'premium' ? 'Premium (₹1,499/mo)' : 'Standard (₹749/mo)'
  const planDesc =
    requiredPlan === 'premium'
      ? 'Unlock Staff details, stylist assignment, and automatic per-service commission tracking.'
      : 'Unlock Billing (invoices & payment status) and Daily & Monthly Sales Reports.'

  return (
    <div className="card" style={{ maxWidth: 620, margin: '36px auto', textAlign: 'center', padding: '36px 28px' }}>
      <div
        style={{
          width: 54,
          height: 54,
          borderRadius: '50%',
          background: 'var(--accent-soft)',
          color: 'var(--accent)',
          display: 'grid',
          placeItems: 'center',
          margin: '0 auto 14px',
        }}
      >
        <Lock size={24} />
      </div>
      <h2 className="font-serif" style={{ margin: 0, fontSize: 28 }}>
        {moduleName} Requires {planLabel}
      </h2>
      <p style={{ color: 'var(--ink-muted)', margin: '10px auto 22px', maxWidth: 460, fontSize: 14.5, lineHeight: 1.55 }}>
        {planDesc}
      </p>
      <button type="button" className="btn btn-primary" onClick={onGoToBilling}>
        <Sparkles size={16} /> Upgrade to {requiredPlan === 'premium' ? 'Premium' : 'Standard'}
      </button>
    </div>
  )
}
