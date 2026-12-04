import React, { useEffect, useState } from 'react';
import { Bookmark, Trash2, Save } from 'lucide-react';
import { api } from '../api/client';
import { InlineSpinner } from './Loader';

export default function SnippetBar({ toolSlug, currentInput, currentConfig = {}, onLoad }) {
  const [snippets, setSnippets] = useState([]);
  const [title, setTitle] = useState('');
  const [saving, setSaving] = useState(false);
  const [open, setOpen] = useState(false);

  const refresh = () => {
    api
      .listSnippets(toolSlug)
      .then((res) => setSnippets(res.snippets || []))
      .catch(() => {});
  };

  useEffect(() => {
    refresh();
  }, [toolSlug]);

  const handleSave = async (e) => {
    e.preventDefault();
    if (!title.trim() || !currentInput) return;
    setSaving(true);
    try {
      await api.createSnippet({
        tool_slug: toolSlug,
        title: title.trim(),
        input: currentInput,
        config_json: JSON.stringify(currentConfig),
      });
      setTitle('');
      refresh();
      setOpen(true);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id) => {
    await api.deleteSnippet(id).catch(() => {});
    refresh();
  };

  return (
    <div style={{ marginTop: 14 }}>
      <div className="toolbar" style={{ marginBottom: 8 }}>
        <form onSubmit={handleSave} className="toolbar-group" style={{ flex: 1 }}>
          <input
            className="input"
            style={{ maxWidth: 240 }}
            placeholder="Save preset name to MySQL..."
            value={title}
            onChange={(e) => setTitle(e.target.value)}
          />
          <button type="submit" className="btn btn-sm" disabled={saving || !title.trim() || !currentInput}>
            {saving ? <InlineSpinner size={13} /> : <Save size={14} />}
            {saving ? 'Saving...' : 'Save Preset'}
          </button>
        </form>
        <button type="button" className="btn btn-sm btn-ghost" onClick={() => setOpen((v) => !v)}>
          <Bookmark size={14} /> Saved ({snippets.length})
        </button>
      </div>

      {open && snippets.length > 0 && (
        <div
          className="card-flat"
          style={{ padding: 12, display: 'flex', flexWrap: 'wrap', gap: 8, background: 'var(--bg-subtle)' }}
        >
          {snippets.map((s) => (
            <div
              key={s.id}
              style={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: 6,
                background: 'var(--surface)',
                border: '1px solid var(--border)',
                borderRadius: 8,
                padding: '4px 8px',
                fontSize: 12,
              }}
            >
              <button
                type="button"
                className="btn-ghost"
                style={{ border: 'none', background: 'none', color: 'var(--text)', cursor: 'pointer', fontWeight: 600, padding: 0 }}
                onClick={() => {
                  let cfg = {};
                  try {
                    cfg = JSON.parse(s.config_json || '{}');
                  } catch {
                    cfg = {};
                  }
                  onLoad(s.input, cfg);
                }}
              >
                {s.title}
              </button>
              <button
                type="button"
                aria-label="Delete preset"
                style={{ border: 'none', background: 'none', color: 'var(--text-dim)', cursor: 'pointer', padding: 2 }}
                onClick={() => handleDelete(s.id)}
              >
                <Trash2 size={12} />
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
