import React from 'react'
import { MessageCircle, Printer, X } from 'lucide-react'
import { formatINR } from '../api/client'
import { buildInvoiceWhatsAppUrl } from '../contact'
import UpiQrBox from './UpiQrBox'

export default function InvoicePrintModal({ invoice, salon, onClose }) {
  if (!invoice) return null
  const balanceDue = Math.max(0, Number(invoice.total_amount || 0) - Number(invoice.paid_amount || 0))
  const waUrl = invoice.payment_status !== 'void' ? buildInvoiceWhatsAppUrl(invoice, salon) : ''

  return (
    <div
      className="modal-backdrop"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div className="modal-card wide printable-invoice">
        <div
          className="no-print"
          style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16, flexWrap: 'wrap', gap: 10 }}
        >
          <strong style={{ fontSize: 15 }}>Invoice Receipt Preview</strong>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
            {waUrl && (
              <a
                href={waUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn-whatsapp btn-sm"
              >
                <MessageCircle size={15} /> Share Bill on WhatsApp
              </a>
            )}
            <button type="button" className="btn btn-primary btn-sm" onClick={() => window.print()}>
              <Printer size={15} /> Print Receipt
            </button>
            <button type="button" className="btn btn-ghost btn-sm" onClick={onClose}>
              <X size={16} />
            </button>
          </div>
        </div>

        <div style={{ border: '1px solid var(--border)', borderRadius: 10, padding: 24 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', gap: 16, borderBottom: '1px solid var(--border)', paddingBottom: 16 }}>
            <div style={{ display: 'flex', gap: 12, alignItems: 'flex-start' }}>
              {salon?.logo_url && (
                <img
                  src={salon.logo_url}
                  alt={`${salon.name} logo`}
                  style={{ width: 54, height: 54, borderRadius: 10, objectFit: 'cover', border: '1px solid var(--border)', flexShrink: 0 }}
                />
              )}
              <div>
                <h2 className="font-serif" style={{ margin: 0, fontSize: 28 }}>{salon?.name}</h2>
                {salon?.tagline && <div style={{ fontSize: 12.5, color: 'var(--accent)', fontWeight: 600 }}>{salon.tagline}</div>}
                <div style={{ fontSize: 13, color: 'var(--ink-muted)', marginTop: 4 }}>
                  {[salon?.address, salon?.city, salon?.state, salon?.pincode].filter(Boolean).join(', ')}
                </div>
                <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>{salon?.phone} • {salon?.email}</div>
                {salon?.gst_number && (
                  <div className="tabular" style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 2 }}>
                    GSTIN: <strong>{salon.gst_number}</strong>
                  </div>
                )}
              </div>
            </div>
            <div style={{ textAlign: 'right' }}>
              <div style={{ fontSize: 12, color: 'var(--ink-muted)', textTransform: 'uppercase', fontWeight: 600 }}>Invoice</div>
              <div className="tabular" style={{ fontSize: 18, fontWeight: 700 }}>{invoice.invoice_number}</div>
              <div style={{ fontSize: 13, color: 'var(--ink-muted)', marginTop: 2 }}>Date: {invoice.invoice_date}</div>
              <div style={{ marginTop: 6 }}>
                <span className={`badge ${invoice.payment_status === 'paid' ? 'badge-sage' : invoice.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                  {invoice.payment_status}
                </span>
              </div>
            </div>
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between', padding: '14px 0', fontSize: 13.5 }}>
            <div>
              <div style={{ fontSize: 11.5, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 600 }}>Billed To</div>
              <div style={{ fontWeight: 700, marginTop: 2 }}>{invoice.customer_name}</div>
              <div style={{ color: 'var(--ink-muted)' }}>{invoice.customer_phone}</div>
            </div>
            <div style={{ textAlign: 'right' }}>
              <div style={{ fontSize: 11.5, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 600 }}>Payment Method</div>
              <div style={{ fontWeight: 600, marginTop: 2, textTransform: 'uppercase' }}>{invoice.payment_method || 'Pending'}</div>
            </div>
          </div>

          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Service / Item</th>
                  <th>Staff</th>
                  <th style={{ textAlign: 'right' }}>Qty</th>
                  <th style={{ textAlign: 'right' }}>Rate</th>
                  <th style={{ textAlign: 'right' }}>Amount</th>
                </tr>
              </thead>
              <tbody>
                {(invoice.items || []).map((it) => (
                  <tr key={it.id}>
                    <td>{it.description}</td>
                    <td style={{ color: 'var(--ink-muted)' }}>{it.staff_name || '—'}</td>
                    <td className="tabular" style={{ textAlign: 'right' }}>{it.qty}</td>
                    <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(it.unit_price)}</td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 600 }}>{formatINR(it.line_total)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div style={{ marginTop: 18, marginLeft: 'auto', maxWidth: 280, display: 'flex', flexDirection: 'column', gap: 6, fontSize: 13.5 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between' }}>
              <span style={{ color: 'var(--ink-muted)' }}>Subtotal</span>
              <span className="tabular">{formatINR(invoice.subtotal)}</span>
            </div>
            {invoice.discount_amount > 0 && (
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--ink-muted)' }}>Discount</span>
                <span className="tabular">-{formatINR(invoice.discount_amount)}</span>
              </div>
            )}
            {invoice.tax_amount > 0 && (
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--ink-muted)' }}>GST ({invoice.tax_pct}%)</span>
                <span className="tabular">{formatINR(invoice.tax_amount)}</span>
              </div>
            )}
            <div style={{ display: 'flex', justifyContent: 'space-between', borderTop: '1px solid var(--border)', paddingTop: 8, fontWeight: 700, fontSize: 16 }}>
              <span>Total</span>
              <span className="tabular">{formatINR(invoice.total_amount)}</span>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--sage)' }}>
              <span>Paid</span>
              <span className="tabular">{formatINR(invoice.paid_amount)}</span>
            </div>
            {balanceDue > 0.01 && invoice.payment_status !== 'void' && (
              <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--danger)', fontWeight: 600 }}>
                <span>Balance Due</span>
                <span className="tabular">{formatINR(balanceDue)}</span>
              </div>
            )}
          </div>

          {balanceDue > 0.01 && invoice.payment_status !== 'void' && salon?.upi_id && (
            <div style={{ marginTop: 18, display: 'flex', justifyContent: 'flex-end' }}>
              <UpiQrBox
                upiId={salon.upi_id}
                salonName={salon.name}
                amount={balanceDue}
                note={invoice.invoice_number}
                size={126}
                compact
              />
            </div>
          )}

          {(invoice.notes || salon?.about) && (
            <div style={{ marginTop: 16, fontSize: 12.5, color: 'var(--ink-muted)', borderTop: '1px dashed var(--border)', paddingTop: 10 }}>
              {invoice.notes && <div>Note: {invoice.notes}</div>}
              {salon?.about && <div>{salon.about}</div>}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
