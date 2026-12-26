import React, { useMemo, useState } from 'react'
import { Plus, Trash2 } from 'lucide-react'
import { apiRequest, formatINR, todayISO } from '../api/client'

const emptyBillLine = () => ({
  entry_id: null,
  service_id: '',
  description: '',
  reference_no: '',
  qty: 1,
  unit_price: 0,
  extra_charge: 0,
})

function buildInitialLines(bill, services) {
  if (!bill || !Array.isArray(bill.items) || bill.items.length === 0) {
    return [emptyBillLine()]
  }
  return bill.items.map((it) => {
    const svc = it.service_id ? services.find((s) => String(s.id) === String(it.service_id)) : null
    const matchesCatalog = Boolean(svc && svc.name === it.description)
    return {
      entry_id: it.entry_id || null,
      service_id: matchesCatalog ? String(svc.id) : '__custom__',
      description: it.description || '',
      reference_no: it.reference_no || '',
      qty: Number(it.qty || 1),
      unit_price: Number(it.unit_price || 0),
      extra_charge: Number(it.extra_charge || 0),
    }
  })
}

export default function BillEditorForm({
  initialBill = null,
  clients = [],
  services = [],
  onCancel,
  onSaved,
  submitLabel,
}) {
  const isEdit = Boolean(initialBill)

  const [clientId, setClientId] = useState(initialBill ? String(initialBill.client_id) : '')
  const [billDate, setBillDate] = useState(initialBill?.bill_date || todayISO())
  const [items, setItems] = useState(() => buildInitialLines(initialBill, services))
  const [discountAmount, setDiscountAmount] = useState(initialBill ? Number(initialBill.discount_amount || 0) : 0)
  const [taxPct, setTaxPct] = useState(initialBill ? Number(initialBill.tax_pct || 0) : 0)
  const [notes, setNotes] = useState(initialBill?.notes || '')
  const [showDiscountGst, setShowDiscountGst] = useState(() =>
    Boolean(
      initialBill &&
        (Number(initialBill.discount_amount || 0) > 0 ||
          Number(initialBill.tax_pct || 0) > 0 ||
          (initialBill.notes || '').trim() !== '')
    )
  )

  const [paymentStatus, setPaymentStatus] = useState(
    initialBill ? initialBill.payment_status || 'unpaid' : 'paid'
  )
  const [paymentMethod, setPaymentMethod] = useState(initialBill?.payment_method || 'upi')
  const [paidAmount, setPaidAmount] = useState(() => {
    if (!initialBill) return ''
    if (initialBill.payment_status === 'paid') return String(initialBill.total_amount ?? 0)
    if (initialBill.payment_status === 'unpaid') return '0'
    return String(initialBill.paid_amount ?? '')
  })

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const usedServiceIds = useMemo(() => {
    const ids = new Set()
    items.forEach((it) => {
      if (it.service_id && it.service_id !== '__custom__') ids.add(String(it.service_id))
    })
    return ids
  }, [items])

  const selectableServices = useMemo(() => {
    return services.filter((s) => s.is_active !== false || usedServiceIds.has(String(s.id)))
  }, [services, usedServiceIds])

  const formSubtotal = useMemo(() => {
    return items.reduce(
      (sum, it) => sum + Number(it.qty || 1) * Number(it.unit_price || 0) + Number(it.extra_charge || 0),
      0
    )
  }, [items])

  const formTotal = useMemo(() => {
    const taxable = Math.max(0, formSubtotal - Number(discountAmount || 0))
    return Math.round((taxable + taxable * (Number(taxPct || 0) / 100)) * 100) / 100
  }, [formSubtotal, discountAmount, taxPct])

  const effectivePaid = useMemo(() => {
    if (paymentStatus === 'paid') return formTotal
    if (paymentStatus === 'unpaid') return 0
    return Math.min(formTotal, Math.max(0, Number(paidAmount || 0)))
  }, [paymentStatus, formTotal, paidAmount])

  const balanceDue = useMemo(() => {
    if (paymentStatus === 'void') return 0
    return Math.max(0, Math.round((formTotal - effectivePaid) * 100) / 100)
  }, [paymentStatus, formTotal, effectivePaid])

  const setLineService = (idx, svcId) => {
    if (svcId === '__custom__') {
      setItems((prev) =>
        prev.map((it, i) => (i === idx ? { ...it, service_id: '__custom__' } : it))
      )
      return
    }
    const svc = services.find((s) => String(s.id) === String(svcId))
    setItems((prev) =>
      prev.map((it, i) => {
        if (i !== idx) return it
        if (!svc) return { ...it, service_id: '', description: '', unit_price: 0 }
        return {
          ...it,
          service_id: String(svc.id),
          description: svc.name,
          unit_price: Number(svc.charges),
        }
      })
    )
    if (!isEdit && svc && Number(svc.gst_pct) > 0 && Number(taxPct) === 0) {
      setTaxPct(Number(svc.gst_pct))
      setShowDiscountGst(true)
    }
  }

  const updateItem = (idx, patch) => {
    setItems((prev) => prev.map((it, i) => (i === idx ? { ...it, ...patch } : it)))
  }

  const handleStatusChange = (nextStatus) => {
    setPaymentStatus(nextStatus)
    setError('')
    if (nextStatus === 'paid') {
      setPaidAmount(String(formTotal))
      if (!paymentMethod) setPaymentMethod('upi')
    } else if (nextStatus === 'unpaid') {
      setPaidAmount('0')
    } else if (nextStatus === 'partial') {
      if (!paymentMethod) setPaymentMethod('upi')
      const origPaid = Number(initialBill?.paid_amount || 0)
      if (origPaid > 0 && origPaid < formTotal) {
        setPaidAmount(String(origPaid))
      } else if (Number(paidAmount || 0) >= formTotal || Number(paidAmount || 0) <= 0) {
        setPaidAmount('')
      }
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')

    if (!clientId) {
      setError('Please select a client.')
      return
    }
    if (items.length === 0) {
      setError('At least one service item is required.')
      return
    }
    if (paymentStatus === 'partial' && formTotal > 0 && (effectivePaid <= 0 || effectivePaid >= formTotal - 0.01)) {
      setError('For Partial status, enter a paid amount greater than ₹0 and less than Net Total (or select Paid / Unpaid).')
      return
    }

    setSaving(true)
    try {
      const payload = {
        client_id: Number(clientId),
        bill_date: billDate,
        discount_amount: Number(discountAmount || 0),
        tax_pct: Number(taxPct || 0),
        paid_amount: effectivePaid,
        payment_status: paymentStatus,
        payment_method:
          paymentStatus === 'unpaid'
            ? ''
            : effectivePaid > 0 || paymentStatus === 'paid'
              ? paymentMethod || 'upi'
              : '',
        notes,
        items: items.map((it) => ({
          entry_id: it.entry_id ? Number(it.entry_id) : null,
          service_id: it.service_id && it.service_id !== '__custom__' ? Number(it.service_id) : null,
          description: it.description,
          reference_no: it.reference_no || '',
          qty: Number(it.qty || 1),
          unit_price: Number(it.unit_price || 0),
          extra_charge: Number(it.extra_charge || 0),
        })),
      }

      const url = isEdit ? `/api/bills/${initialBill.id}` : '/api/bills'
      const method = isEdit ? 'PUT' : 'POST'
      const res = await apiRequest(url, { method, body: payload })
      onSaved?.(res.bill)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const statusOptions = isEdit
    ? [
        { id: 'paid', label: 'Paid', activeClass: 'btn-emerald' },
        { id: 'partial', label: 'Partial', activeClass: 'btn-primary' },
        { id: 'unpaid', label: 'Unpaid', activeClass: 'btn-primary' },
        { id: 'void', label: 'Void', activeClass: 'btn-danger' },
      ]
    : [
        { id: 'paid', label: 'Paid', activeClass: 'btn-emerald' },
        { id: 'partial', label: 'Partial', activeClass: 'btn-primary' },
        { id: 'unpaid', label: 'Unpaid', activeClass: 'btn-primary' },
      ]

  const paidTotalChangedOnPaidBill =
    isEdit &&
    initialBill?.payment_status === 'paid' &&
    paymentStatus === 'paid' &&
    Math.abs(formTotal - Number(initialBill?.total_amount || 0)) > 0.01

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
      {error && <div className="alert-error" style={{ marginBottom: 0 }}>{error}</div>}

      <div className="entry-grid">
        <div className="field mobile-span-2 col-span-3">
          <label className="label">Client <span className="req">*</span></label>
          <select
            className="select"
            required
            value={clientId}
            onChange={(e) => {
              const nextClientId = e.target.value
              setClientId(nextClientId)
              if (isEdit && nextClientId !== String(initialBill.client_id)) {
                setItems((prev) => prev.map((it) => ({ ...it, entry_id: null })))
              }
            }}
          >
            <option value="">-- Select Client --</option>
            {clients.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name} ({c.mobile})
              </option>
            ))}
          </select>
        </div>
        <div className="field mobile-span-2">
          <label className="label">Bill Date</label>
          <input
            type="date"
            className="input"
            value={billDate}
            onChange={(e) => setBillDate(e.target.value)}
          />
        </div>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        {items.map((it, idx) => {
          const lineTotal = Number(it.qty || 1) * Number(it.unit_price || 0) + Number(it.extra_charge || 0)
          return (
            <div
              key={idx}
              style={{
                border: '1px solid var(--border)',
                borderRadius: 10,
                padding: 12,
                background: 'var(--surface-warm)',
                display: 'flex',
                flexDirection: 'column',
                gap: 10,
              }}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                <span style={{ fontWeight: 700, fontSize: 12.5, color: 'var(--ink-muted)' }}>
                  Service #{idx + 1}
                </span>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span className="tabular" style={{ fontWeight: 700, fontSize: 14, color: 'var(--accent)' }}>
                    {formatINR(lineTotal)}
                  </span>
                  {items.length > 1 && (
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      style={{ padding: '4px 6px', minHeight: 28 }}
                      onClick={() => setItems((p) => p.filter((_, i) => i !== idx))}
                      title="Remove service"
                    >
                      <Trash2 size={14} color="var(--danger)" />
                    </button>
                  )}
                </div>
              </div>

              <div className="entry-grid">
                <div className="field mobile-span-2 col-span-2">
                  <label className="label">Service <span className="req">*</span></label>
                  <select
                    className="select"
                    required={it.service_id !== '__custom__'}
                    value={it.service_id}
                    onChange={(e) => setLineService(idx, e.target.value)}
                  >
                    <option value="">-- Choose Service --</option>
                    {selectableServices.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name} — {formatINR(s.charges)}{s.is_active === false ? ' (Inactive)' : ''}
                      </option>
                    ))}
                    <option value="__custom__">Other (Custom Item)</option>
                  </select>
                  {it.service_id === '__custom__' && (
                    <input
                      className="input"
                      style={{ marginTop: 6 }}
                      required
                      placeholder="Enter service description..."
                      value={it.description}
                      onChange={(e) => updateItem(idx, { description: e.target.value })}
                    />
                  )}
                </div>

                <div className="field">
                  <label className="label">Charges (₹)</label>
                  <input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    step="0.01"
                    className="input tabular"
                    value={it.unit_price}
                    onChange={(e) => updateItem(idx, { unit_price: e.target.value })}
                  />
                </div>

                <div className="field">
                  <label className="label">Qty</label>
                  <input
                    type="number"
                    inputMode="numeric"
                    min={1}
                    className="input tabular"
                    value={it.qty}
                    onChange={(e) => updateItem(idx, { qty: e.target.value })}
                  />
                </div>
              </div>

              <div className="grid-2">
                <div className="field">
                  <label className="label">Ref / Ack No. (Optional)</label>
                  <input
                    className="input input-sm mono"
                    placeholder="e.g. ACK-1024"
                    value={it.reference_no}
                    onChange={(e) => updateItem(idx, { reference_no: e.target.value })}
                  />
                </div>
                <div className="field">
                  <label className="label">Extra Charge (₹)</label>
                  <input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    step="0.01"
                    className="input input-sm tabular"
                    value={it.extra_charge}
                    onChange={(e) => updateItem(idx, { extra_charge: e.target.value })}
                  />
                </div>
              </div>
            </div>
          )
        })}

        <div>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => setItems((p) => [...p, emptyBillLine()])}
          >
            <Plus size={13} /> Add Service
          </button>
        </div>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8 }}>
          <label className="label">Bill Status</label>
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            onClick={() => setShowDiscountGst((v) => !v)}
          >
            {showDiscountGst ? 'Hide Discount / GST / Notes' : '+ Discount / GST / Notes'}
          </button>
        </div>

        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          {statusOptions.map((opt) => (
            <button
              key={opt.id}
              type="button"
              className={`btn btn-sm ${paymentStatus === opt.id ? opt.activeClass : 'btn-secondary'}`}
              onClick={() => handleStatusChange(opt.id)}
            >
              {opt.label}
            </button>
          ))}
        </div>

        {paidTotalChangedOnPaidBill && (
          <div style={{ fontSize: 12, color: 'var(--accent)', background: 'var(--accent-soft)', padding: '6px 10px', borderRadius: 7 }}>
            Paid status sets full {formatINR(formTotal)} as collected. Switch to <strong>Partial</strong> if only {formatINR(initialBill.paid_amount)} was paid.
          </div>
        )}

        {paymentStatus === 'void' && (
          <div style={{ fontSize: 12, color: 'var(--danger)', background: 'var(--danger-soft)', padding: '6px 10px', borderRadius: 7 }}>
            Voided bills are excluded from revenue totals and unlink any attached data entries.
          </div>
        )}

        {(paymentStatus === 'paid' || paymentStatus === 'partial') && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
              <span className="label" style={{ marginRight: 4 }}>Payment Mode:</span>
              {[
                { id: 'upi', label: 'UPI / GPay' },
                { id: 'cash', label: 'Cash' },
                { id: 'card', label: 'Card' },
                { id: 'bank_transfer', label: 'Bank' },
              ].map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  className={`btn btn-sm ${paymentMethod === opt.id ? 'btn-primary' : 'btn-secondary'}`}
                  onClick={() => setPaymentMethod(opt.id)}
                >
                  {opt.label}
                </button>
              ))}
            </div>

            {paymentStatus === 'partial' && (
              <div className="grid-2" style={{ alignItems: 'end' }}>
                <div className="field">
                  <label className="label">Paid Amount (₹) <span className="req">*</span></label>
                  <input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    max={formTotal}
                    step="0.01"
                    className="input input-sm tabular"
                    placeholder={`Less than ${formTotal}`}
                    value={paidAmount}
                    onChange={(e) => setPaidAmount(e.target.value)}
                  />
                </div>
                <div style={{ fontSize: 13, paddingBottom: 6 }}>
                  Balance Due: <strong className="tabular" style={{ color: 'var(--danger)' }}>{formatINR(balanceDue)}</strong>
                </div>
              </div>
            )}
          </div>
        )}
      </div>

      {showDiscountGst && (
        <div className="entry-grid">
          <div className="field">
            <label className="label">Discount (₹)</label>
            <input
              type="number"
              inputMode="decimal"
              min={0}
              step="0.01"
              className="input input-sm tabular"
              value={discountAmount}
              onChange={(e) => setDiscountAmount(e.target.value)}
            />
          </div>
          <div className="field">
            <label className="label">GST (%)</label>
            <input
              type="number"
              inputMode="decimal"
              min={0}
              max={28}
              step="0.5"
              className="input input-sm tabular"
              value={taxPct}
              onChange={(e) => setTaxPct(e.target.value)}
            />
          </div>
          <div className="field mobile-span-2 col-span-2">
            <label className="label">Note / Remarks</label>
            <input
              className="input input-sm"
              placeholder="Optional receipt note"
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
            />
          </div>
        </div>
      )}

      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: 10,
          flexWrap: 'wrap',
          paddingTop: 10,
          borderTop: '1px solid var(--border)',
        }}
      >
        <div>
          <div className="tabular" style={{ fontWeight: 700, fontSize: 18 }}>
            Total: {formatINR(formTotal)}
          </div>
          <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
            {paymentStatus === 'void'
              ? 'Status: Void'
              : `Paid: ${formatINR(effectivePaid)}${balanceDue > 0.01 ? ` • Due: ${formatINR(balanceDue)}` : ''}`}
          </div>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <button type="button" className="btn btn-secondary" onClick={onCancel}>
            Cancel
          </button>
          <button type="submit" className="btn btn-primary" disabled={saving}>
            {saving ? 'Saving...' : submitLabel || (isEdit ? 'Save Changes' : 'Create & View Receipt')}
          </button>
        </div>
      </div>
    </form>
  )
}
