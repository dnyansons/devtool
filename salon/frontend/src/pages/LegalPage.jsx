import React from 'react'
import { ArrowLeft, FileText, Lock, MessageCircle, RefreshCw, ShieldCheck } from 'lucide-react'
import BrandMark from '../components/BrandMark'
import { SUPPORT_CONTACT, buildWhatsAppUrl } from '../contact'

const DOCS = [
  { key: 'privacy', label: 'Privacy Policy', icon: Lock },
  { key: 'terms', label: 'Terms & Conditions', icon: FileText },
  { key: 'refund-policy', label: 'Trial & Refund Policy', icon: RefreshCw },
]

export default function LegalPage({ activeDoc = 'privacy', onSelectDoc, onBackHome }) {
  const doc = DOCS.some((d) => d.key === activeDoc) ? activeDoc : 'privacy'

  return (
    <div className="auth-page" style={{ paddingBottom: 56 }}>
      <div className="hero-ambient-orb orb-rose" aria-hidden="true" />
      <div className="hero-ambient-orb orb-gold" aria-hidden="true" />

      <header className="home-nav">
        <div className="home-nav-inner">
          <button
            type="button"
            onClick={onBackHome}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 10,
              background: 'none',
              border: 'none',
              padding: 0,
              cursor: 'pointer',
              color: 'inherit',
              textAlign: 'left',
            }}
          >
            <BrandMark />
            <div>
              <div style={{ fontWeight: 700, fontSize: 16, lineHeight: 1.1 }}>DnyansonsDesk</div>
              <div className="home-nav-subtitle" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                Legal &amp; Compliance
              </div>
            </div>
          </button>

          <button type="button" className="btn btn-secondary btn-sm" onClick={onBackHome}>
            <ArrowLeft size={14} /> Back to Home
          </button>
        </div>
      </header>

      <main className="home-wrap" style={{ paddingTop: 28, maxWidth: 920 }}>
        <div style={{ marginBottom: 18 }}>
          <span className="section-eyebrow" style={{ marginBottom: 8 }}>
            <ShieldCheck size={12} /> Effective Date: December 17, 2026
          </span>
          <h1 className="font-serif" style={{ margin: '0 0 8px', fontSize: 36, fontWeight: 400, lineHeight: 1.12 }}>
            {doc === 'privacy'
              ? 'Privacy Policy'
              : doc === 'terms'
              ? 'Terms & Conditions'
              : '7-Day Trial, Cancellation & Refund Policy'}
          </h1>
          <p style={{ margin: 0, color: 'var(--ink-muted)', fontSize: 14.5 }}>
            Transparent data protection, commercial subscription terms, and manual billing policies for{' '}
            <strong>{SUPPORT_CONTACT.brand}</strong> (operated by {SUPPORT_CONTACT.company}).
          </p>
        </div>

        <div className="tabs" style={{ marginBottom: 20 }}>
          {DOCS.map((item) => {
            const Icon = item.icon
            return (
              <button
                key={item.key}
                type="button"
                className={`tab-btn ${doc === item.key ? 'active' : ''}`}
                onClick={() => onSelectDoc(item.key)}
              >
                <Icon size={14} /> {item.label}
              </button>
            )
          })}
        </div>

        <article className="card" style={{ padding: '26px 24px', lineHeight: 1.7, fontSize: 14.5 }}>
          {doc === 'privacy' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>1. Who We Are &amp; Scope</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  <strong>DnyansonsDesk</strong> is a multi-tenant salon management software platform provided by{' '}
                  <strong>{SUPPORT_CONTACT.company}</strong>. This Privacy Policy explains how we collect, store,
                  process, and safeguard account information provided by salon businesses (&ldquo;Tenants&rdquo;) and
                  appointment/billing records stored by salons on behalf of their guests, in line with applicable Indian
                  law including the Digital Personal Data Protection Act, 2023 (DPDP Act).
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>2. Information We Collect &amp; Store</h2>
                <ul style={{ margin: 0, paddingLeft: 20, color: 'var(--ink-muted)' }}>
                  <li>
                    <strong>Salon Business &amp; Account Details:</strong> Salon name, unique portal slug, owner name,
                    phone number, login email, bcrypt-hashed password, address, city/state/pincode, GSTIN, business logo,
                    and merchant UPI ID configured for customer checkouts.
                  </li>
                  <li>
                    <strong>Salon Operational Records (Entered by the Salon):</strong> End-customer names, phone numbers,
                    gender/visit notes, appointment schedules, service menus, invoices, payment statuses, and staff
                    commission profiles.
                  </li>
                  <li>
                    <strong>Subscription &amp; Billing References:</strong> Chosen monthly plan tier, trial timestamps,
                    manual payment method claims, UTR/transaction references, and verified subscription periods.
                  </li>
                </ul>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>3. Tenant Data Isolation &amp; Ownership</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Each salon operates inside an isolated workspace (<code>/s/&lt;salon-id&gt;/login</code>) scoped by
                  strict tenant isolation (<code>salon_id</code>). Salons retain full ownership of the client lists,
                  bookings, and billing history they enter. DnyansonsDesk does <strong>not</strong> sell, rent, or trade
                  salon customer phone numbers or sales figures to third-party advertisers or competing salons.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>4. WhatsApp &amp; UPI QR Links</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  1-click WhatsApp support, appointment reminder, and invoice sharing buttons use official WhatsApp web
                  links (<code>wa.me</code>) pre-filled directly in your browser. Nothing is transmitted to WhatsApp
                  unless you explicitly click Send inside WhatsApp. Similarly, customer UPI QR codes generate standard{' '}
                  <code>upi://pay</code> payment strings locally for the salon&apos;s configured UPI ID; DnyansonsDesk does
                  not store customer bank PINs, card numbers, or UPI credentials.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>5. Security, Retention &amp; Deletion Requests</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Owner passwords are stored using one-way bcrypt hashing, and authenticated sessions use signed bearer
                  tokens. Salons may export billing/sales records as CSV or request full account correction or deletion
                  by contacting{' '}
                  <a href={SUPPORT_CONTACT.emailHref} style={{ color: 'var(--accent)', fontWeight: 600 }}>
                    {SUPPORT_CONTACT.email}
                  </a>{' '}
                  or WhatsApp{' '}
                  <a
                    href={buildWhatsAppUrl('Hi DnyansonsDesk Team, I have a data privacy / deletion request.')}
                    target="_blank"
                    rel="noopener noreferrer"
                    style={{ color: 'var(--wa-dark)', fontWeight: 600 }}
                  >
                    {SUPPORT_CONTACT.phoneDisplay}
                  </a>
                  .
                </p>
              </section>
            </div>
          )}

          {doc === 'terms' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>1. Acceptance of Terms</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  By creating a salon workspace or signing into <strong>DnyansonsDesk</strong>, you represent that you
                  are authorized to act on behalf of your salon business and agree to these Terms &amp; Conditions and our
                  Privacy Policy.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>2. Dedicated Salon Accounts &amp; Security</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Every registered salon receives a unique portal ID (<code>/s/&lt;salon-id&gt;/login</code>). You are
                  responsible for keeping your salon password confidential and ensuring that staff accessing the desk
                  follow proper client privacy practices. Notify us immediately if you suspect unauthorized access.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>3. Plans, 7-Day Free Trial &amp; Verification</h2>
                <ul style={{ margin: 0, paddingLeft: 20, color: 'var(--ink-muted)' }}>
                  <li>
                    <strong>7-Day Trial Only:</strong> New salons receive a 7-day evaluation period. DnyansonsDesk does
                    not provide an unlimited free tier; access automatically locks after 7 days unless upgraded to a paid
                    plan.
                  </li>
                  <li>
                    <strong>Monthly Tiers:</strong> Basic (₹499/month — Booking + Customers), Standard (₹749/month —
                    Booking + Billing + Reports), and Premium (₹1,499/month — All Modules + Staff Commissions).
                  </li>
                  <li>
                    <strong>Manual Payment Verification:</strong> When paying via DnyansonsDesk UPI QR, bank transfer, or
                    WhatsApp screenshot, subscriptions are activated for 30-day cycles once verified by Platform Admin.
                  </li>
                </ul>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>4. Salon Responsibility for Billing, GST &amp; UPI</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Salons are solely responsible for configuring accurate service rates, GST percentages/GSTIN, staff
                  commission rules, and their own valid business UPI ID before collecting customer payments. Always
                  confirm actual fund receipt in your bank/UPI app before marking a customer invoice as paid.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>5. Acceptable Use &amp; Governing Law</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  You agree not to submit unlawful content, attempt cross-tenant access, or abuse WhatsApp reminder tools
                  for spam. DnyansonsDesk is governed by the laws of India, with disputes subject to Indian courts.
                </p>
              </section>
            </div>
          )}

          {doc === 'refund-policy' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>1. 7-Day Free Trial Guarantee</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Every newly registered salon gets <strong>7 full days of trial access</strong> at zero charge so you can
                  test appointment booking, customer history, UPI QR receipts, staff commissions, and reports with your
                  real team before making any payment.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>2. No Auto-Debit &amp; Easy Cancellation</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Because subscription renewals are processed per 30-day cycle via manual UPI/Bank confirmation, there are
                  no surprise auto-debits. If you choose not to continue after a billing period, simply do not renew;
                  your salon workspace moves to expired read-locked mode without further charges.
                </p>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>3. Refund Policy</h2>
                <ul style={{ margin: 0, paddingLeft: 20, color: 'var(--ink-muted)' }}>
                  <li>
                    <strong>Duplicate or Erroneous Payments:</strong> If you accidentally pay twice for the same cycle or
                    transfer an incorrect excess amount, send your UTR/reference number via WhatsApp or email within 7
                    days—verified excess payments are refunded to your original UPI/bank account within 5–7 working
                    days.
                  </li>
                  <li>
                    <strong>Rejected Claims:</strong> If a submitted payment request cannot be matched to a bank credit,
                    no subscription fee is charged or kept by DnyansonsDesk.
                  </li>
                  <li>
                    <strong>Activated Monthly Cycles:</strong> Once a 30-day cycle is verified and active following your
                    7-day trial, monthly fees (₹499 / ₹749 / ₹1,499) are generally non-refundable for the remainder of
                    that cycle. Plan upgrades take effect immediately upon verification.
                  </li>
                </ul>
              </section>

              <section>
                <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>4. Billing &amp; Grievance Contact</h2>
                <p style={{ margin: 0, color: 'var(--ink-muted)' }}>
                  Contact <strong>{SUPPORT_CONTACT.contactPerson}</strong> ({SUPPORT_CONTACT.company}) at{' '}
                  <a href={SUPPORT_CONTACT.emailHref} style={{ color: 'var(--accent)', fontWeight: 600 }}>
                    {SUPPORT_CONTACT.email}
                  </a>{' '}
                  or WhatsApp/Phone{' '}
                  <a href={SUPPORT_CONTACT.phoneHref} style={{ color: 'var(--accent)', fontWeight: 600 }}>
                    {SUPPORT_CONTACT.phoneDisplay}
                  </a>{' '}
                  ({SUPPORT_CONTACT.supportHours}).
                </p>
              </section>
            </div>
          )}
        </article>
      </main>
    </div>
  )
}
