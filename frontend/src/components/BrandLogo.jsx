import React, { useId } from 'react';

/**
 * Dnyan Spark (<✦>) SVG emblem for Dnyansons.
 * Scopes SVG gradient IDs per instance to prevent DOM ID collisions across navbar, sidebar, and footer.
 */
export function BrandLogo({ size = 36, className = 'brand-logo' }) {
  const uid = useId().replace(/:/g, '');
  const bgId = `dnyan-bg-${uid}`;
  const sparkId = `dnyan-spark-${uid}`;

  return (
    <span className={className} style={{ width: size, height: size }} aria-hidden="true">
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 64 64"
        width={size}
        height={size}
        style={{ display: 'block' }}
      >
        <defs>
          <linearGradient id={bgId} x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#4338ca" />
            <stop offset="60%" stopColor="#4f46e5" />
            <stop offset="100%" stopColor="#0891b2" />
          </linearGradient>
          <linearGradient id={sparkId} x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stopColor="#ffffff" />
            <stop offset="100%" stopColor="#cffafe" />
          </linearGradient>
        </defs>
        <rect width="64" height="64" rx="16" fill={`url(#${bgId})`} />
        <rect
          x="1"
          y="1"
          width="62"
          height="62"
          rx="15"
          fill="none"
          stroke="rgba(255,255,255,0.22)"
          strokeWidth="1.5"
        />
        <path
          d="M22.5 20L11.5 32L22.5 44"
          fill="none"
          stroke="rgba(255,255,255,0.9)"
          strokeWidth="5"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <path
          d="M41.5 20L52.5 32L41.5 44"
          fill="none"
          stroke="rgba(255,255,255,0.9)"
          strokeWidth="5"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <path
          d="M32 16.5C33.2 26.8 35.2 28.8 43.5 32C35.2 35.2 33.2 37.2 32 47.5C30.8 37.2 28.8 35.2 20.5 32C28.8 28.8 30.8 26.8 32 16.5Z"
          fill={`url(#${sparkId})`}
        />
      </svg>
    </span>
  );
}

/**
 * Shared Dnyansons brand mark + wordmark lockup used across header, sidebar, and footer.
 */
export function BrandLockup({ subtitle = 'Software & Web Engineering', onClick, style, href = '/' }) {
  const handleClick = (e) => {
    if (!onClick) return;
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
    e.preventDefault();
    onClick(e);
  };
  return (
    <a href={href} className="brand" style={{ textDecoration: 'none', color: 'inherit', ...style }} onClick={handleClick}>
      <BrandLogo />
      <div>
        <div className="brand-title">Dnyansons</div>
        <div className="brand-sub">{subtitle}</div>
      </div>
    </a>
  );
}
