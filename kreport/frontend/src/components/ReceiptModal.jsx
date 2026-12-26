import React, { useEffect, useState } from 'react'
import { Download, Printer, Link2, Check, MessageCircle, X, Pencil, ArrowLeft } from 'lucide-react'
import { apiRequest, buildWhatsAppReceiptUrl, downloadBillPDF, formatAadhaar, formatINR } from '../api/client'
import UpiQrBox from './UpiQrBox'
import BillEditorForm from './BillEditorForm'

export default function ReceiptModal({
  bill,
  center,
  onClose,
  onUpdated,
  clients: propClients,
  services: propServices,
  initialEdit = false,
}) {
  const [currentBill, setCurrentBill] = useState(bill)
  const [isEditing, setIsEditing] = useState(false)
  const [copied, setCopied] = useState(false)
  const [downloading, setDownloading] = useState(false)
  const [localClients, setLocalClients] = useState([])
  const [localServices, setLocalServices] = useState([])
  const [loadingMeta, setLoadingMeta] = useState(false)
  const [editError, setEditError] = useState('')

  useEffect(() => {
    setCurrentBill(bill)
    setEditError('')
    setIsEditing(false)
  }, [bill])

  const availClients = propClients && propClients.length > 0 ? propClients : localClients
  const availServices = propServices && propServices.length > 0 ? propServices : localServices

  const enterEditMode = async () => {
    setEditError('')
    if (availClients.length > 0 && availServices.length > 0) {
      setIsEditing(true)
      return
    }
    setLoadingMeta(true)
    try {
      const [cRes, sRes] = await Promise.all([
        availClients.length > 0 ? Promise.resolve({ clients: availClients }) : apiRequest('/api/clients'),
        availServices.length > 0 ? Promise.resolve({ services: availServices }) : apiRequest('/api/services'),
      ])
      if (cRes.clients) setLocalClients(cRes.clients)
      if (sRes.services) setLocalServices(sRes.services)
      setIsEditing(true)
    } catch (err) {
      setEditError(err.message || 'Could not load clients and services for editing')
    } finally {
      setLoadingMeta(false)
    }
  }

  useEffect(() => {
    if (bill && initialEdit) {
      enterEditMode()
    }
  }, [bill?.id, initialEdit])

  if (!currentBill) return null

  const balanceDue = Math.max(0, Number(currentBill.total_amount || 0) - Number(currentBill.paid_amount || 0))
  const feedbackUrl = currentBill.feedback_token ? `${window.location.origin}/feedback/${currentBill.feedback_token}` : ''
  const waUrl = currentBill.payment_status !== 'void' ? buildWhatsAppReceiptUrl(currentBill, center, feedbackUrl) : ''

  const handleDownloadPDF = async () => {
    setDownloading(true)
    try {
      await downloadBillPDF(currentBill.id, currentBill.bill_number)
    } finally {
      setDownloading(false)
    }
  }

  const copyFeedbackLink = () => {
    if (!feedbackUrl) return
    if (navigator.clipboard) {
      navigator.clipboard.writeText(feedbackUrl).catch(() => {})
    }
    setCopied(true)
    setTimeout(() => setCopied(false), 1800)
  }

  return (
    <div
      className="modal-backdrop"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div className="modal-card wide">
        {isEditing ? (
          <>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14, flexWrap: 'wrap', gap: 8 }}>
              <strong style={{ fontSize: 15.5 }}>Edit Receipt — {currentBill.bill_number}</strong>
              <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                {!initialEdit && (
                  <button type="button" className="btn btn-secondary btn-sm" onClick={() => setIsEditing(false)}>
                    <ArrowLeft size={14} /> Preview
                  </button>
                )}
                <button type="button" className="btn btn-ghost btn-sm" onClick={onClose} aria-label="Close">
                  <X size={16} />
                </button>
              </div>
            </div>

            <BillEditorForm
              key={`${currentBill.id}-${availServices.length}`}
              initialBill={currentBill}
              clients={availClients}
              services={availServices}
              submitLabel="Save Receipt Changes"
              onCancel={() => {
                if (initialEdit) {
                  onClose()
                } else {
                  setIsEditing(false)
                }
              }}
              onSaved={(updated) => {
                setCurrentBill(updated)
                setIsEditing(false)
                onUpdated?.(updated)
              }}
            />
          </>
        ) : (
          <>
            <div className="no-print" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14, flexWrap: 'wrap', gap: 8 }}>
              <strong style={{ fontSize: 15 }}>Receipt Preview — {currentBill.bill_number}</strong>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                <button type="button" className="btn btn-secondary btn-sm" onClick={enterEditMode} disabled={loadingMeta}>
                  <Pencil size={14} /> {loadingMeta ? 'Loading...' : 'Edit Receipt'}
                </button>
                <button type="button" className="btn btn-primary btn-sm" onClick={handleDownloadPDF} disabled={downloading}>
                  <Download size={14} /> {downloading ? 'Generating PDF...' : 'Download PDF Receipt'}
                </button>
                <button type="button" className="btn btn-secondary btn-sm" onClick={() => window.print()}>
                  <Printer size={14} /> Print
                </button>
                {feedbackUrl && (
                  <button type="button" className="btn btn-secondary btn-sm" onClick={copyFeedbackLink}>
                    {copied ? <Check size={14} /> : <Link2 size={14} />}
                    {copied ? 'Feedback Link Copied' : 'Copy Feedback Link'}
                  </button>
                )}
                {waUrl && (
                  <a href={waUrl} target="_blank" rel="noopener noreferrer" className="btn btn-whatsapp btn-sm">
                    <MessageCircle size={14} /> WhatsApp
                  </a>
                )}
                <button type="button" className="btn btn-ghost btn-sm" onClick={onClose} aria-label="Close">
                  <X size={16} />
                </button>
              </div>
            </div>

            {editError && <div className="alert-error no-print">{editError}</div>}

            <div style={{ border: '1px solid var(--border)', borderRadius: 10, padding: 22, background: '#fff' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 16, borderBottom: '1px solid var(--border)', paddingBottom: 14, flexWrap: 'wrap' }}>
                <div>
                  <h2 style={{ margin: 0, fontSize: 21, fontWeight: 700 }}>{center?.name || 'KReport Service Kendra'}</h2>
                  {center?.tagline && <div style={{ fontSize: 12.5, color: 'var(--accent)', fontWeight: 600 }}>{center.tagline}</div>}
                  <div style={{ fontSize: 12.5, color: 'var(--ink-muted)', marginTop: 4 }}>
                    {[center?.address, center?.city, center?.state, center?.pincode].filter(Boolean).join(', ')}
                  </div>
                  <div style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
                    {[center?.phone, center?.email].filter(Boolean).join(' • ')}
                  </div>
                  {center?.gst_number && (
                    <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)', marginTop: 2 }}>
                      GSTIN: <strong>{center.gst_number}</strong>
                    </div>
                  )}
                </div>
                <div style={{ textAlign: 'right' }}>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Payment Receipt</div>
                  <div className="mono" style={{ fontSize: 17, fontWeight: 700, marginTop: 2 }}>{currentBill.bill_number}</div>
                  <div style={{ fontSize: 12.5, color: 'var(--ink-muted)', marginTop: 2 }}>Date: {currentBill.bill_date}</div>
                  <div style={{ marginTop: 6 }}>
                    <button
                      type="button"
                      className={`badge badge-cap ${currentBill.payment_status === 'paid' ? 'badge-sage' : currentBill.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}
                      style={{ border: 'none', cursor: 'pointer' }}
                      onClick={enterEditMode}
                      title="Click to edit receipt or change status"
                    >
                      {currentBill.payment_status}
                    </button>
                  </div>
                </div>
              </div>

              <div style={{ display: 'flex', justifyContent: 'space-between', padding: '14px 0', gap: 16, flexWrap: 'wrap' }}>
                <div>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Client Details</div>
                  <div style={{ fontWeight: 700, fontSize: 15, marginTop: 2 }}>{currentBill.client_name}</div>
                  <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>
                    Mobile: <span className="mono">{currentBill.client_mobile}</span>
                    {currentBill.client_email ? ` • ${currentBill.client_email}` : ''}
                  </div>
                  {currentBill.client_aadhar && (
                    <div style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
                      Aadhaar: <span className="mono">{formatAadhaar(currentBill.client_aadhar, true)}</span>
                    </div>
                  )}
                  {currentBill.client_address && (
                    <div style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>{currentBill.client_address}</div>
                  )}
                </div>
                <div style={{ textAlign: 'right' }}>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Payment Mode</div>
                  <div style={{ fontWeight: 700, textTransform: 'uppercase', marginTop: 2 }}>
                    {(currentBill.payment_method || 'pending').replace('_', ' ')}
                  </div>
                  {currentBill.created_by && (
                    <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 3 }}>Issued by: {currentBill.created_by}</div>
                  )}
                </div>
              </div>

              <div className="table-wrap" style={{ border: '1px solid var(--border)', borderRadius: 8 }}>
                <table>
                  <thead>
                    <tr>
                      <th>#</th>
                      <th>Service / Particulars</th>
                      <th>Ref No.</th>
                      <th style={{ textAlign: 'right' }}>Qty</th>
                      <th style={{ textAlign: 'right' }}>Charges</th>
                      <th style={{ textAlign: 'right' }}>Extra</th>
                      <th style={{ textAlign: 'right' }}>Amount</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(currentBill.items || []).map((it, idx) => (
                      <tr key={it.id || idx}>
                        <td className="mono">{idx + 1}</td>
                        <td style={{ fontWeight: 500 }}>{it.description}</td>
                        <td className="mono" style={{ color: 'var(--ink-muted)', fontSize: 12 }}>{it.reference_no || '—'}</td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{it.qty}</td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(it.unit_price)}</td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(it.extra_charge)}</td>
                        <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(it.line_total)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginTop: 18, gap: 18, flexWrap: 'wrap' }}>
                <div style={{ flex: '1 1 260px', fontSize: 12.5, color: 'var(--ink-muted)' }}>
                  {currentBill.notes && (
                    <div style={{ marginBottom: 8 }}>
                      <strong>Remarks:</strong> {currentBill.notes}
                    </div>
                  )}
                  {feedbackUrl && (
                    <div style={{ padding: 10, borderRadius: 8, background: 'var(--accent-soft)', color: 'var(--ink)', fontSize: 12 }}>
                      <div style={{ fontWeight: 700, color: 'var(--accent)' }}>Share Feedback</div>
                      <div className="mono" style={{ fontSize: 11, marginTop: 2, wordBreak: 'break-all' }}>{feedbackUrl}</div>
                    </div>
                  )}
                </div>

                <div style={{ display: 'flex', gap: 16, alignItems: 'flex-start', flexWrap: 'wrap', flex: '1 1 240px', justifyContent: 'flex-end' }}>
                  {balanceDue > 0.01 && currentBill.payment_status !== 'void' && center?.upi_id && (
                    <UpiQrBox
                      upiId={center.upi_id}
                      centerName={center.name}
                      amount={balanceDue}
                      note={currentBill.bill_number}
                      size={104}
                    />
                  )}

                  <div style={{ minWidth: 200, width: '100%', maxWidth: 260, display: 'flex', flexDirection: 'column', gap: 6, fontSize: 13.5 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <span style={{ color: 'var(--ink-muted)' }}>Subtotal</span>
                      <span className="tabular">{formatINR(currentBill.subtotal)}</span>
                    </div>
                    {Number(currentBill.discount_amount) > 0 && (
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <span style={{ color: 'var(--ink-muted)' }}>Discount</span>
                        <span className="tabular">-{formatINR(currentBill.discount_amount)}</span>
                      </div>
                    )}
                    {Number(currentBill.tax_amount) > 0 && (
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <span style={{ color: 'var(--ink-muted)' }}>GST ({currentBill.tax_pct}%)</span>
                        <span className="tabular">{formatINR(currentBill.tax_amount)}</span>
                      </div>
                    )}
                    <div style={{ display: 'flex', justifyContent: 'space-between', borderTop: '1px solid var(--border)', paddingTop: 7, fontWeight: 700, fontSize: 15.5 }}>
                      <span>Net Total</span>
                      <span className="tabular">{formatINR(currentBill.total_amount)}</span>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--sage)' }}>
                      <span>Paid</span>
                      <span className="tabular">{formatINR(currentBill.paid_amount)}</span>
                    </div>
                    {balanceDue > 0.01 && currentBill.payment_status !== 'void' && (
                      <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--danger)', fontWeight: 700 }}>
                        <span>Balance Due</span>
                        <span className="tabular">{formatINR(balanceDue)}</span>
                      </div>
                    )}
                  </div>
                </div>
              </div>

              {center?.receipt_footer && (
                <div style={{ marginTop: 18, paddingTop: 10, borderTop: '1px dashed var(--border)', fontSize: 12, color: 'var(--ink-muted)', textAlign: 'center' }}>
                  {center.receipt_footer}
                </div>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  )
}
