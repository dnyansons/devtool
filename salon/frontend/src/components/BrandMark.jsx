import React from 'react'

/**
 * Shared DnyansonsDesk emblem backed by public/favicon.svg so header, sidebar,
 * footer, admin panel, and browser favicon share a single vector source.
 */
export default function BrandMark({ size = 38, alt = '' }) {
  const radius = Math.max(8, Math.round((size / 38) * 11))
  return (
    <img
      src="/favicon.svg"
      alt={alt}
      width={size}
      height={size}
      aria-hidden={alt === '' ? 'true' : undefined}
      style={{
        width: size,
        height: size,
        borderRadius: radius,
        display: 'block',
        flexShrink: 0,
        boxShadow: '0 6px 16px rgba(145, 35, 84, 0.36)',
      }}
    />
  )
}
