import React, { useMemo, useRef, useState } from 'react';
import { ChevronLeft, ChevronRight, FileSpreadsheet, Layers, Scissors } from 'lucide-react';
import ProductShowcaseCard from './ProductShowcaseCard';

const TAB_ICONS = {
  'file-spreadsheet': FileSpreadsheet,
  scissors: Scissors,
};

/**
 * Interactive horizontal slider for flagship products, defaulting to KReport.
 */
export default function ProductCarousel({
  products = [],
  defaultProductId = 'kreport',
  onNavigate,
  showReveal = false,
}) {
  const initialIndex = useMemo(() => {
    const idx = products.findIndex((p) => p.id === defaultProductId);
    return idx >= 0 ? idx : 0;
  }, [products, defaultProductId]);

  const [activeIndex, setActiveIndex] = useState(initialIndex);
  const touchStartX = useRef(null);

  if (!products.length) return null;

  const total = products.length;
  const safeIndex = Math.min(Math.max(activeIndex, 0), total - 1);

  const goPrev = () => setActiveIndex((prev) => (prev - 1 + total) % total);
  const goNext = () => setActiveIndex((prev) => (prev + 1) % total);

  const handleTouchStart = (e) => {
    if (e.touches && e.touches.length === 1) {
      touchStartX.current = e.touches[0].clientX;
    }
  };

  const handleTouchEnd = (e) => {
    if (touchStartX.current === null || !e.changedTouches || !e.changedTouches.length) return;
    const dx = e.changedTouches[0].clientX - touchStartX.current;
    touchStartX.current = null;
    if (Math.abs(dx) < 45) return;
    if (dx < 0) goNext();
    else goPrev();
  };

  return (
    <div
      data-reveal={showReveal ? '' : undefined}
      className={showReveal ? 'product-carousel home-reveal' : 'product-carousel'}
      role="region"
      aria-roledescription="carousel"
      aria-label="Dnyansons Products"
    >
      {total > 1 && (
        <div className="product-carousel-toolbar">
          <div className="product-carousel-tabs" role="tablist" aria-label="Select product slide">
            {products.map((prod, idx) => {
              const isSelected = idx === safeIndex;
              const Icon = TAB_ICONS[prod.icon] || Layers;
              const accent = prod.accent || 'var(--accent)';
              return (
                <button
                  key={prod.id}
                  type="button"
                  role="tab"
                  aria-selected={isSelected}
                  className={isSelected ? 'product-carousel-tab is-active' : 'product-carousel-tab'}
                  style={
                    isSelected
                      ? {
                          borderColor: accent,
                          background: prod.accentBg || 'var(--accent-soft)',
                          color: accent,
                        }
                      : undefined
                  }
                  onClick={() => setActiveIndex(idx)}
                >
                  <Icon size={14} />
                  <span>{prod.shortLabel || prod.name}</span>
                  {prod.id === defaultProductId && (
                    <span className="product-carousel-default-pill">Default</span>
                  )}
                </button>
              );
            })}
          </div>

          <div className="product-carousel-controls">
            <span className="product-carousel-counter" aria-live="polite">
              {safeIndex + 1} / {total}
            </span>
            <button
              type="button"
              className="btn btn-sm product-carousel-arrow"
              onClick={goPrev}
              aria-label="Previous product slide"
              title="Previous product"
            >
              <ChevronLeft size={15} />
            </button>
            <button
              type="button"
              className="btn btn-sm product-carousel-arrow"
              onClick={goNext}
              aria-label="Next product slide"
              title="Next product"
            >
              <ChevronRight size={15} />
            </button>
          </div>
        </div>
      )}

      <div
        className="product-carousel-viewport"
        onTouchStart={handleTouchStart}
        onTouchEnd={handleTouchEnd}
      >
        <div
          className="product-carousel-track"
          style={{ transform: `translateX(-${safeIndex * 100}%)` }}
        >
          {products.map((prod, idx) => (
            <div key={prod.id} className="product-carousel-slide" role="tabpanel">
              <ProductShowcaseCard
                product={prod}
                onNavigate={onNavigate}
                isActive={idx === safeIndex}
              />
            </div>
          ))}
        </div>
      </div>

      {total > 1 && (
        <div className="product-carousel-dots" aria-label="Slide pagination">
          {products.map((prod, idx) => {
            const isSelected = idx === safeIndex;
            return (
              <button
                key={prod.id}
                type="button"
                aria-label={`Show ${prod.shortLabel || prod.name}`}
                aria-pressed={isSelected}
                className={isSelected ? 'product-carousel-dot is-active' : 'product-carousel-dot'}
                style={isSelected ? { background: prod.accent || 'var(--accent)' } : undefined}
                onClick={() => setActiveIndex(idx)}
              />
            );
          })}
        </div>
      )}
    </div>
  );
}
