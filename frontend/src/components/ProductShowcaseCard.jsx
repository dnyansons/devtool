import React from 'react';
import { ArrowRight, CheckCircle2, FileSpreadsheet, Layers, MessageCircle, Scissors } from 'lucide-react';

const PRODUCT_ICONS = {
  'file-spreadsheet': FileSpreadsheet,
  scissors: Scissors,
};

/**
 * Shared SaaS product showcase card with responsive product screenshot preview.
 */
export default function ProductShowcaseCard({
  product,
  onNavigate,
  showReveal = false,
  isActive = true,
}) {
  const Icon = PRODUCT_ICONS[product.icon] || Layers;
  const accent = product.accent || '#db2777';
  const accentBg = product.accentBg || 'rgba(219, 39, 119, 0.14)';
  const accentBorder = product.accentBorder || 'rgba(219, 39, 119, 0.30)';
  const barTint = product.barTint || 'rgba(219, 39, 119, 0.06)';
  const tabStop = isActive ? undefined : -1;

  return (
    <div
      data-reveal={showReveal ? '' : undefined}
      className={showReveal ? 'service-card home-reveal' : 'service-card'}
      style={{ gap: 14, borderColor: accentBorder }}
      aria-hidden={!isActive}
    >
      <div className="product-showcase-grid">
        {/* Left: Product overview, highlights, plans & stack */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <div
              style={{
                width: 40,
                height: 40,
                borderRadius: 10,
                background: accentBg,
                border: `1px solid ${accentBorder}`,
                color: accent,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                flexShrink: 0,
              }}
            >
              <Icon size={18} />
            </div>
            <div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <strong style={{ fontSize: 16 }}>{product.name}</strong>
                <span
                  className="badge"
                  style={{
                    background: accentBg,
                    color: accent,
                    border: `1px solid ${accentBorder}`,
                  }}
                >
                  {product.badge}
                </span>
              </div>
              <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 2 }}>{product.tagline}</div>
            </div>
          </div>

          <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
            {product.description}
          </p>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            {product.highlights.map((pt) => (
              <div key={pt} style={{ display: 'flex', alignItems: 'flex-start', gap: 8, fontSize: 12.5 }}>
                <CheckCircle2 size={14} color="var(--green)" style={{ flexShrink: 0, marginTop: 2 }} />
                <span>{pt}</span>
              </div>
            ))}
          </div>

          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {product.plans.map((pl) => (
              <span key={pl} className="stat-chip" style={{ fontSize: 12, fontWeight: 700 }}>
                {pl}
              </span>
            ))}
          </div>

          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
            {product.stacks.map((st) => (
              <span key={st} className="nav-badge">
                {st}
              </span>
            ))}
          </div>
        </div>

        {/* Right: Product UI screenshot */}
        {product.previewImage && (
          <div className="product-preview-frame" style={{ borderColor: accentBorder }}>
            <div className="product-preview-bar" style={{ background: barTint }}>
              <div className="product-preview-dots" aria-hidden="true">
                <span style={{ background: '#fb7185' }} />
                <span style={{ background: '#fbbf24' }} />
                <span style={{ background: '#34d399' }} />
              </div>
              <code style={{ fontSize: 11, color: 'var(--text)' }}>{product.previewUrl || '/login'}</code>
              <span className="badge badge-easy" style={{ fontSize: 10 }}>
                {product.previewBadge || 'Live UI'}
              </span>
            </div>
            <img
              src={product.previewImage}
              alt={product.previewAlt || product.name}
              className="product-preview-img"
              width={960}
              height={511}
              decoding="async"
              loading="lazy"
            />
          </div>
        )}
      </div>

      <div
        style={{
          paddingTop: 10,
          borderTop: '1px solid var(--border)',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          flexWrap: 'wrap',
          gap: 10,
        }}
      >
        <span className="badge badge-easy">{product.trialSummary}</span>

        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          <a
            href={product.whatsappDemoUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn-whatsapp btn-sm"
            tabIndex={tabStop}
          >
            <MessageCircle size={13} /> {product.whatsappCtaLabel || 'WhatsApp Demo'}
          </a>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            tabIndex={tabStop}
            onClick={() =>
              onNavigate({
                page: 'contact',
                service: product.inquiryService,
                tech_stack: 'React + Go',
                budget: 'MVP / 2–4 Weeks',
                message: product.inquiryMessage,
              })
            }
          >
            {product.primaryCtaLabel || 'Book Live Demo'} <ArrowRight size={13} />
          </button>
        </div>
      </div>
    </div>
  );
}

