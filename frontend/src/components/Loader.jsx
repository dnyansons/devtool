import React from 'react';
import { BrandLogo } from './BrandLogo';

/**
 * Slim fixed top progress bar displayed during route transitions and initial API sync.
 */
export function TopProgressBar({ active }) {
  return (
    <div
      className={`top-progress-bar ${active ? 'is-active' : ''}`}
      role="progressbar"
      aria-hidden={!active}
      aria-valuetext={active ? 'Loading page' : undefined}
    >
      <div className="top-progress-indicator" />
    </div>
  );
}

/**
 * Crisp inline circular spinner for buttons and compact controls.
 */
export function InlineSpinner({ size = 14 }) {
  return (
    <span
      className="ds-inline-spinner"
      style={{ width: size, height: size }}
      aria-hidden="true"
    />
  );
}

/**
 * Branded, mobile-responsive page loader with optional shimmer skeleton previews.
 * Variants: 'cards' | 'list' | 'detail' | 'compact'
 */
export function PageLoader({
  label = 'Loading...',
  sublabel = 'Syncing workspace data...',
  variant = 'cards',
  count = 3,
}) {
  const items = Array.from({ length: count });

  return (
    <div className="ds-loader-wrap" role="status" aria-live="polite">
      <div className="ds-loader-header">
        <div className="ds-loader-orb" aria-hidden="true">
          <span className="ds-loader-ring" />
          <BrandLogo size={28} className="ds-loader-brand" />
        </div>
        <div className="ds-loader-copy">
          <div className="ds-loader-title">{label}</div>
          {sublabel && <div className="ds-loader-sub">{sublabel}</div>}
        </div>
      </div>

      {variant === 'cards' && (
        <div className="ds-skeleton-grid" aria-hidden="true">
          {items.map((_, i) => (
            <div key={i} className="ds-skeleton-card">
              <div className="ds-skeleton-row" style={{ justifyContent: 'space-between' }}>
                <span className="ds-shimmer ds-skel-pill" />
                <span className="ds-shimmer ds-skel-icon" />
              </div>
              <span className="ds-shimmer ds-skel-line lg" />
              <span className="ds-shimmer ds-skel-line" />
              <span className="ds-shimmer ds-skel-line sm" />
            </div>
          ))}
        </div>
      )}

      {variant === 'list' && (
        <div className="ds-skeleton-list" aria-hidden="true">
          {items.map((_, i) => (
            <div key={i} className="ds-skeleton-card ds-skeleton-list-item">
              <div className="ds-skeleton-row" style={{ justifyContent: 'space-between', flexWrap: 'wrap', gap: 10 }}>
                <span className="ds-shimmer ds-skel-line" style={{ width: '58%', minWidth: 160 }} />
                <div className="ds-skeleton-row" style={{ gap: 6 }}>
                  <span className="ds-shimmer ds-skel-pill" />
                  <span className="ds-shimmer ds-skel-pill" />
                </div>
              </div>
              <span className="ds-shimmer ds-skel-line sm" />
            </div>
          ))}
        </div>
      )}

      {variant === 'detail' && (
        <div className="ds-skeleton-detail" aria-hidden="true">
          <div className="ds-skeleton-card">
            <div className="ds-skeleton-row" style={{ gap: 8 }}>
              <span className="ds-shimmer ds-skel-pill" />
              <span className="ds-shimmer ds-skel-pill" />
            </div>
            <span className="ds-shimmer ds-skel-line lg" style={{ width: '72%' }} />
            <span className="ds-shimmer ds-skel-line" />
            <span className="ds-shimmer ds-skel-line sm" />
          </div>
          <div className="ds-skeleton-detail-split">
            <div className="ds-skeleton-card">
              <span className="ds-shimmer ds-skel-line" style={{ width: '46%' }} />
              <span className="ds-shimmer ds-skel-block" />
            </div>
            <div className="ds-skeleton-card">
              <span className="ds-shimmer ds-skel-line" style={{ width: '52%' }} />
              <span className="ds-shimmer ds-skel-block" />
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
