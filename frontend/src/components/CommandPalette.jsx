import React, { useEffect, useMemo, useState } from 'react';
import { Search, Wrench, BookOpen, CornerDownLeft, Sparkles, Scale } from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS } from '../data/catalog';

export default function CommandPalette({ open, onClose, onNavigate, questions = [], comparisons = [] }) {
  const [query, setQuery] = useState('');

  useEffect(() => {
    if (open) setQuery('');
  }, [open]);

  const items = useMemo(() => {
    const q = query.trim().toLowerCase();
    const all = [
      ...DEVELOPER_TOOLS.map((t) => ({
        kind: 'Tool',
        title: t.name,
        subtitle: t.tagline,
        action: () => onNavigate({ page: 'tool', id: t.id }),
      })),
      ...AI_TOOLS.map((t) => ({
        kind: 'AI Tool',
        title: t.name,
        subtitle: t.tagline,
        action: () => onNavigate({ page: 'ai-tool', id: t.id }),
      })),
      ...comparisons.map((c) => ({
        kind: 'Comparison',
        title: c.title,
        subtitle: c.summary,
        action: () => onNavigate({ page: 'comparison', slug: c.slug }),
      })),
      ...INTERVIEW_CATEGORIES.map((c) => ({
        kind: 'Interview Section',
        title: c.name,
        subtitle: c.description,
        action: () => onNavigate({ page: 'interview', category: c.id }),
      })),
      ...questions.map((item) => ({
        kind: item.category.replace('_', ' '),
        title: item.title,
        subtitle: item.summary,
        action: () => onNavigate({ page: 'question', slug: item.slug, category: item.category }),
      })),
    ];
    if (!q) return all.slice(0, 12);
    return all
      .filter((x) => x.title.toLowerCase().includes(q) || x.subtitle.toLowerCase().includes(q) || x.kind.toLowerCase().includes(q))
      .slice(0, 14);
  }, [query, questions, comparisons, onNavigate]);

  if (!open) return null;

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-box" onClick={(e) => e.stopPropagation()}>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 10,
            padding: '12px 16px',
            borderBottom: '1px solid var(--border)',
          }}
        >
          <Search size={17} color="var(--text-muted)" />
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Jump to any developer tool, interview category, or question..."
            style={{
              border: 'none',
              background: 'transparent',
              color: 'var(--text)',
              fontSize: 14,
              outline: 'none',
              width: '100%',
            }}
            onKeyDown={(e) => {
              if (e.key === 'Escape') onClose();
              if (e.key === 'Enter' && items[0]) {
                items[0].action();
                onClose();
              }
            }}
          />
          <span className="kbd">ESC</span>
        </div>

        <div style={{ maxHeight: '55vh', overflowY: 'auto', padding: 8 }}>
          {items.length === 0 ? (
            <div style={{ padding: 24, textAlign: 'center', color: 'var(--text-dim)', fontSize: 13 }}>
              No matching tools or interview topics.
            </div>
          ) : (
            items.map((item, idx) => (
              <button
                key={`${item.kind}-${item.title}-${idx}`}
                type="button"
                className="nav-item"
                style={{ padding: '10px 12px' }}
                onClick={() => {
                  item.action();
                  onClose();
                }}
              >
                <div className="nav-item-left" style={{ alignItems: 'flex-start', flex: 1 }}>
                  {item.kind === 'Tool' ? (
                    <Wrench size={15} color="var(--accent-hover)" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : item.kind === 'AI Tool' ? (
                    <Sparkles size={15} color="#8b5cf6" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : item.kind === 'Comparison' ? (
                    <Scale size={15} color="#f59e0b" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : (
                    <BookOpen size={15} color="var(--cyan)" style={{ flexShrink: 0, marginTop: 2 }} />
                  )}
                  <div style={{ minWidth: 0, flex: 1 }}>
                    <div style={{ fontWeight: 600, color: 'var(--text)', fontSize: 13 }}>{item.title}</div>
                    <div style={{ fontSize: 11, color: 'var(--text-dim)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {item.subtitle}
                    </div>
                  </div>
                </div>
                <span className="nav-badge" style={{ display: 'inline-flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                  {item.kind} <CornerDownLeft size={11} />
                </span>
              </button>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
