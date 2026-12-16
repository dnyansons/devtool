import React, { useEffect, useState } from 'react'
import { Check, Clock, CreditCard, MessageCircle, QrCode, Send, ShieldCheck, Sparkles } from 'lucide-react'
import { apiRequest, formatINR } from '../api/client'
import { SUPPORT_CONTACT, buildWhatsAppUrl } from '../contact'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'
import UpiQrBox from '../components/UpiQrBox'

export default function SubscriptionPage() {
  const { salon } = useAuth()
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const [checkoutPlan, setCheckoutPlan] = useState(null)
  const [paymentMethod, setPaymentMethod] = useState('upi')
  const [referenceId, setReferenceId] = useState('')
  const [note, setNote] = useState('')
  const [modalErr, setModalErr] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest('/api/subscription')
      setData(res)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const openCheckout = (plan) => {
    setCheckoutPlan(plan)
    setPaymentMethod('upi')
    setReferenceId('')
    setNote('')
    setModalErr('')
  }

  const submitPaymentRequest = async (e) => {
    e.preventDefault()
    if (!checkoutPlan) return
    setSubmitting(true)
    setModalErr('')
    setError('')
    setSuccess('')
    try {
      const res = await apiRequest('/api/subscription/requests', {
        method: 'POST',
        body: {
          plan_code: checkoutPlan.code,
          payment_method: paymentMethod,
          reference_id: referenceId,
          note,
        },
      })
      setSuccess(`${res.message} (Ref: ${res.request?.reference_id})`)
      setCheckoutPlan(null)
      load()
    } catch (err) {
      setModalErr(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  const buildSubscriptionWhatsAppLink = (plan, method = paymentMethod, ref = referenceId) => {
    const methodLabel =
      method === 'upi'
        ? 'UPI (GPay / PhonePe / Paytm)'
        : method === 'bank_transfer'
        ? 'Bank Transfer (IMPS / NEFT)'
        : method === 'whatsapp'
        ? 'WhatsApp Screenshot'
        : method
    const lines = [
      'Hello DnyansonsDesk Team, I paid / want to activate our salon subscription:',
      `Salon: ${salon?.name || ''} (ID: ${salon?.slug || ''})`,
      `Plan: ${plan?.name || ''} (${formatINR(plan?.monthly_price_inr || 0)}/month)`,
      `Method: ${methodLabel}`,
      ref ? `UTR / Ref: ${ref}` : 'Attaching payment screenshot shortly.',
    ]
    const waDigits = (data?.collection?.whatsapp_number || SUPPORT_CONTACT.whatsappNumber).replace(/\D/g, '')
    return `https://wa.me/${waDigits}?text=${encodeURIComponent(lines.join('\n'))}`
  }

  if (loading) return <div className="card">Loading subscription details...</div>

  const sub = data?.subscription
  const plans = data?.plans || []
  const payments = data?.payments || []
  const requests = data?.requests || []
  const collection = data?.collection || {}
  const pendingReq = requests.find((rq) => rq.status === 'pending')

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Subscription & Pricing</h1>
          <p className="page-sub">
            7-day free trial for every salon — pay via UPI / Bank Transfer or WhatsApp, and Platform Admin activates your cycle.
          </p>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}
      {success && <div className="alert-success">{success}</div>}

      {pendingReq && (
        <div
          className="card"
          style={{
            marginBottom: 18,
            borderColor: '#ecc58c',
            background: '#fffaf0',
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            flexWrap: 'wrap',
            gap: 12,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <Clock size={20} color="var(--amber)" />
            <div>
              <div style={{ fontWeight: 700, fontSize: 14.5 }}>
                Activation Request Pending Verification ({pendingReq.plan_code.toUpperCase()} • {formatINR(pendingReq.amount_inr)})
              </div>
              <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>
                Ref: <code>{pendingReq.reference_id}</code> ({pendingReq.payment_method.replace('_', ' ').toUpperCase()}) • Submitted{' '}
                {new Date(pendingReq.created_at).toLocaleString('en-IN')}
              </div>
            </div>
          </div>
          <a
            href={buildSubscriptionWhatsAppLink(
              plans.find((p) => p.code === pendingReq.plan_code) || {
                name: pendingReq.plan_code,
                monthly_price_inr: pendingReq.amount_inr,
              },
              pendingReq.payment_method,
              pendingReq.reference_id
            )}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn-whatsapp btn-sm"
          >
            <MessageCircle size={14} /> Send Screenshot on WhatsApp
          </a>
        </div>
      )}

      <div
        className="card"
        style={{
          marginBottom: 22,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          flexWrap: 'wrap',
          gap: 14,
        }}
      >
        <div>
          <div style={{ fontSize: 12.5, textTransform: 'uppercase', fontWeight: 700, color: 'var(--ink-muted)' }}>
            Current Workspace Plan
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginTop: 4, flexWrap: 'wrap' }}>
            <span className="font-serif" style={{ fontSize: 28 }}>
              {sub?.plan_name} — ₹{sub?.monthly_price_inr}/month
            </span>
            <span
              className={`badge ${
                sub?.effective_status === 'active'
                  ? 'badge-sage'
                  : sub?.effective_status === 'trialing'
                  ? 'badge-amber'
                  : 'badge-danger'
              }`}
            >
              {sub?.effective_status}
            </span>
          </div>
          <div style={{ fontSize: 13.5, color: 'var(--ink-muted)', marginTop: 4 }}>
            {sub?.effective_status === 'trialing' &&
              `Your 7-day free trial ends in ${sub.trial_days_remaining} day${
                sub.trial_days_remaining === 1 ? '' : 's'
              } (${new Date(sub.trial_ends_at).toLocaleDateString('en-IN')}).`}
            {sub?.effective_status === 'active' &&
              sub.current_period_end &&
              `Active through ${new Date(sub.current_period_end).toLocaleDateString('en-IN')}.`}
            {sub?.effective_status === 'expired' &&
              'Your 7-day free trial or billing period has ended. Pay below & submit your UTR/screenshot for activation.'}
          </div>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--ink-muted)', fontSize: 13 }}>
          <ShieldCheck size={18} color="var(--sage)" /> No unlimited free tier — verified manual activation
        </div>
      </div>

      <div className="grid-3" style={{ marginBottom: 24 }}>
        {plans.map((p) => {
          const isCurrent = sub?.plan_code === p.code && sub?.effective_status === 'active'
          return (
            <div
              key={p.code}
              className="card"
              style={{
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'space-between',
                borderColor: p.popular ? 'var(--accent)' : 'var(--border)',
                borderWidth: p.popular ? 2 : 1,
              }}
            >
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontWeight: 700, fontSize: 16 }}>{p.name}</span>
                  {p.popular && (
                    <span className="badge badge-rose">
                      <Sparkles size={11} /> Popular
                    </span>
                  )}
                </div>
                <div className="tabular" style={{ fontSize: 32, fontWeight: 700, marginTop: 10 }}>
                  {formatINR(p.monthly_price_inr)}
                  <span style={{ fontSize: 13, fontWeight: 500, color: 'var(--ink-muted)' }}>/month</span>
                </div>
                <div style={{ fontSize: 13.5, fontWeight: 600, color: 'var(--accent)', marginTop: 4 }}>{p.summary}</div>

                <ul
                  style={{
                    listStyle: 'none',
                    padding: 0,
                    margin: '16px 0 20px',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 9,
                    fontSize: 13.5,
                  }}
                >
                  {(p.features || []).map((f, idx) => (
                    <li key={idx} style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                      <Check size={15} color="var(--sage)" style={{ marginTop: 2, flexShrink: 0 }} />
                      <span>{f}</span>
                    </li>
                  ))}
                </ul>
              </div>

              <button
                type="button"
                className={`btn ${isCurrent ? 'btn-secondary' : 'btn-primary'}`}
                style={{ width: '100%' }}
                onClick={() => openCheckout(p)}
              >
                <CreditCard size={15} />
                {isCurrent ? 'Renew 30 Days' : `Pay & Subscribe (${formatINR(p.monthly_price_inr)})`}
              </button>
            </div>
          )
        })}
      </div>

      {requests.length > 0 && (
        <div className="card" style={{ padding: 0, overflow: 'hidden', marginBottom: 20 }}>
          <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border)', fontWeight: 700 }}>
            Activation Payment Requests
          </div>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Reference / UTR</th>
                  <th>Plan</th>
                  <th>Method</th>
                  <th>Status</th>
                  <th>Admin Note</th>
                  <th style={{ textAlign: 'right' }}>Amount</th>
                </tr>
              </thead>
              <tbody>
                {requests.map((rq) => (
                  <tr key={rq.id}>
                    <td className="tabular" style={{ fontWeight: 600 }}>{rq.reference_id}</td>
                    <td style={{ textTransform: 'capitalize', fontWeight: 600 }}>{rq.plan_code}</td>
                    <td style={{ textTransform: 'uppercase', fontSize: 12 }}>{rq.payment_method.replace('_', ' ')}</td>
                    <td>
                      <span
                        className={`badge ${
                          rq.status === 'approved'
                            ? 'badge-sage'
                            : rq.status === 'rejected'
                            ? 'badge-danger'
                            : 'badge-amber'
                        }`}
                      >
                        {rq.status}
                      </span>
                    </td>
                    <td style={{ color: 'var(--ink-muted)', fontSize: 13 }}>{rq.admin_note || '—'}</td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(rq.amount_inr)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
        <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border)', fontWeight: 700 }}>
          Verified Subscription Payment History
        </div>
        {payments.length === 0 ? (
          <div style={{ padding: 24, color: 'var(--ink-muted)', fontSize: 13.5 }}>
            No verified subscription payments recorded yet.
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Reference</th>
                  <th>Plan</th>
                  <th>Method</th>
                  <th>Period</th>
                  <th style={{ textAlign: 'right' }}>Amount</th>
                </tr>
              </thead>
              <tbody>
                {payments.map((pm) => (
                  <tr key={pm.id}>
                    <td className="tabular" style={{ fontWeight: 600 }}>{pm.reference_id}</td>
                    <td style={{ textTransform: 'capitalize', fontWeight: 600 }}>{pm.plan_code}</td>
                    <td style={{ textTransform: 'uppercase' }}>{pm.payment_method}</td>
                    <td className="tabular" style={{ color: 'var(--ink-muted)' }}>
                      {new Date(pm.period_start).toLocaleDateString('en-IN')} – {new Date(pm.period_end).toLocaleDateString('en-IN')}
                    </td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(pm.amount_inr)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div
        className="card"
        style={{
          marginTop: 20,
          borderColor: 'var(--wa-border)',
          background: 'linear-gradient(135deg, #ffffff 0%, var(--wa-soft) 100%)',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          flexWrap: 'wrap',
          gap: 14,
        }}
      >
        <div>
          <h3 style={{ margin: '0 0 4px', fontSize: 16 }}>Need help with billing, upgrades, or GST receipts?</h3>
          <p style={{ margin: 0, fontSize: 13.5, color: 'var(--ink-muted)' }}>
            Reach DnyansonsDesk onboarding &amp; billing support directly on WhatsApp ({SUPPORT_CONTACT.phoneDisplay}) or{' '}
            {SUPPORT_CONTACT.email}.
          </p>
        </div>
        <a
          href={buildWhatsAppUrl('Hi DnyansonsDesk Support, I have a question about our salon subscription plan.')}
          target="_blank"
          rel="noopener noreferrer"
          className="btn btn-whatsapp btn-sm"
        >
          <MessageCircle size={15} /> Chat on WhatsApp
        </a>
      </div>

      {checkoutPlan && (
        <Modal
          title={`Pay & Request ${checkoutPlan.name} Plan`}
          subtitle={`${formatINR(checkoutPlan.monthly_price_inr)}/month • 30-day cycle activated by Admin after verification`}
          wide
          onClose={() => setCheckoutPlan(null)}
        >
          {modalErr && <div className="alert-error">{modalErr}</div>}

          <form onSubmit={submitPaymentRequest}>
            <div style={{ background: 'var(--surface-alt)', padding: 14, borderRadius: 10, marginBottom: 14 }}>
              <div style={{ fontWeight: 700 }}>
                Step 1: Pay {formatINR(checkoutPlan.monthly_price_inr)} via UPI QR, Bank Transfer, or WhatsApp
              </div>
              <div style={{ fontSize: 13, color: 'var(--ink-muted)', marginTop: 4 }}>
                Mention Salon ID <code>{salon?.slug}</code> in payment notes, then submit your UTR/Ref below or send a screenshot on WhatsApp.
              </div>
            </div>

            {collection.upi_id ? (
              <div style={{ marginBottom: 16 }}>
                <UpiQrBox
                  upiId={collection.upi_id}
                  salonName={collection.upi_name || 'DnyansonsDesk'}
                  amount={checkoutPlan.monthly_price_inr}
                  note={`${salon?.slug || 'salon'}-${checkoutPlan.code}`}
                  size={175}
                  compact
                />
                {collection.bank_details && (
                  <div
                    style={{
                      marginTop: 10,
                      padding: 12,
                      borderRadius: 10,
                      background: 'var(--surface-warm)',
                      border: '1px solid var(--border)',
                      fontSize: 13,
                    }}
                  >
                    <strong>Bank Transfer Details:</strong> {collection.bank_details}
                  </div>
                )}
              </div>
            ) : (
              <div
                style={{
                  marginBottom: 16,
                  padding: 14,
                  borderRadius: 12,
                  border: '1px solid var(--wa-border)',
                  background: 'var(--wa-soft)',
                  fontSize: 13.5,
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontWeight: 700, color: 'var(--wa-dark)' }}>
                  <QrCode size={16} /> Pay via DnyansonsDesk Support ({SUPPORT_CONTACT.phoneDisplay})
                </div>
                <div style={{ marginTop: 4, color: 'var(--ink-muted)' }}>
                  Tap <strong>Send Screenshot on WhatsApp</strong> below to receive DnyansonsDesk&apos;s UPI QR/bank link and confirm payment immediately.
                  {collection.bank_details ? ` Bank Details: ${collection.bank_details}` : ''}
                </div>
              </div>
            )}

            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Payment Method *</label>
                <select className="select" value={paymentMethod} onChange={(e) => setPaymentMethod(e.target.value)}>
                  <option value="upi">UPI (GPay / PhonePe / Paytm)</option>
                  <option value="bank_transfer">Bank Transfer (IMPS / NEFT)</option>
                  <option value="whatsapp">WhatsApp Confirmation</option>
                  <option value="cash">Cash / Direct</option>
                </select>
              </div>
              <div className="field">
                <label>
                  UTR / Transaction Reference {paymentMethod === 'upi' || paymentMethod === 'bank_transfer' ? '*' : '(Optional)'}
                </label>
                <input
                  className="input"
                  placeholder={paymentMethod === 'whatsapp' ? 'Optional (or auto-generated)' : 'e.g. 435109823412'}
                  value={referenceId}
                  onChange={(e) => setReferenceId(e.target.value)}
                  required={paymentMethod === 'upi' || paymentMethod === 'bank_transfer'}
                />
              </div>
            </div>

            <div className="field">
              <label>Note (Optional)</label>
              <input
                className="input"
                placeholder="e.g. Paid from owner PhonePe, please activate 30 days"
                value={note}
                onChange={(e) => setNote(e.target.value)}
              />
            </div>

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
              <a
                href={buildSubscriptionWhatsAppLink(checkoutPlan)}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn-whatsapp btn-sm"
              >
                <MessageCircle size={15} /> Send Screenshot on WhatsApp
              </a>
              <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
                <button type="button" className="btn btn-secondary" onClick={() => setCheckoutPlan(null)}>
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={submitting}>
                  <Send size={14} /> {submitting ? 'Submitting...' : 'Submit Payment Request'}
                </button>
              </div>
            </div>
          </form>
        </Modal>
      )}
    </div>
  )
}
