import React from 'react';

function renderInline(text) {
  const parts = [];
  const regex = /(`[^`]+`|\*\*[^*]+\*\*)/g;
  let last = 0;
  let match;
  let k = 0;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > last) {
      parts.push(text.slice(last, match.index));
    }
    const token = match[0];
    if (token.startsWith('`')) {
      parts.push(
        <code
          key={k++}
          className="mono"
          style={{
            background: 'var(--surface-3)',
            padding: '1px 6px',
            borderRadius: 5,
            fontSize: '0.9em',
            color: 'var(--cyan)',
          }}
        >
          {token.slice(1, -1)}
        </code>
      );
    } else {
      parts.push(<strong key={k++}>{token.slice(2, -2)}</strong>);
    }
    last = match.index + token.length;
  }
  if (last < text.length) parts.push(text.slice(last));
  return parts;
}

export default function MarkdownLite({ text = '' }) {
  const lines = text.split('\n');
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6, fontSize: 14, lineHeight: 1.65 }}>
      {lines.map((line, i) => {
        const trimmed = line.trim();
        if (!trimmed) return <div key={i} style={{ height: 4 }} />;
        if (trimmed.startsWith('- ')) {
          return (
            <div key={i} style={{ display: 'flex', gap: 8, paddingLeft: 6 }}>
              <span style={{ color: 'var(--accent-hover)' }}>•</span>
              <span>{renderInline(trimmed.slice(2))}</span>
            </div>
          );
        }
        return <div key={i}>{renderInline(line)}</div>;
      })}
    </div>
  );
}
