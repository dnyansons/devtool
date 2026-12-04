import React, { useEffect, useState } from 'react';
import { Scale, Search, ArrowLeft, ArrowRight, CheckCircle2 } from 'lucide-react';
import { api } from '../api/client';
import { PageLoader } from '../components/Loader';

export default function ComparisonsHub({ slug, onNavigate }) {
  const [items, setItems] = useState([]);
  const [selected, setSelected] = useState(null);
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (slug) {
      setLoading(true);
      api
        .getComparison(slug)
        .then(setSelected)
        .catch(() => setSelected(null))
        .finally(() => setLoading(false));
      return;
    }
    setSelected(null);
    setLoading(true);
    const t = setTimeout(() => {
      api
        .listComparisons({ category, search })
        .then((res) => setItems(res.comparisons || []))
        .catch(() => setItems([]))
        .finally(() => setLoading(false));
    }, 120);
    return () => clearTimeout(t);
  }, [slug, category, search]);

  if (slug) {
    if (loading) {
      return (
        <PageLoader
          label="Loading comparison"
          sublabel="Fetching benchmark criteria & code examples..."
          variant="detail"
        />
      );
    }
    if (!selected) {
      return (
        <div className="card-flat" style={{ padding: 32, textAlign: 'center' }}>
          <p>Comparison not found.</p>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'comparisons' })}>
            Back to All Comparisons
          </button>
        </div>
      );
    }

    return (
      <div>
        <div className="toolbar" style={{ marginBottom: 16 }}>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'comparisons' })}>
            <ArrowLeft size={14} /> All Comparisons
          </button>
          <span className="badge badge-accent">{selected.category}</span>
        </div>

        <div className="card-flat" style={{ marginBottom: 18 }}>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 10 }}>
            <span className="badge badge-cyan">{selected.left_name}</span>
            <span style={{ color: 'var(--text-dim)', fontWeight: 700, fontSize: 12 }}>VS</span>
            <span className="badge badge-accent">{selected.right_name}</span>
          </div>
          <h1 style={{ margin: '0 0 8px 0', fontSize: 18, fontWeight: 800 }}>{selected.title}</h1>
          <p style={{ margin: '0 0 12px 0', color: 'var(--text-muted)', fontSize: 13.5 }}>{selected.summary}</p>
          <div className="alert alert-info">
            <Scale size={17} style={{ flexShrink: 0, marginTop: 2 }} />
            <div>
              <strong>Architecture Verdict: </strong>
              {selected.verdict}
            </div>
          </div>
        </div>

        {/* Comparison Table */}
        <div className="card-flat" style={{ marginBottom: 18 }}>
          <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
            Side-by-Side Technical Breakdown
          </strong>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Criterion</th>
                  <th>{selected.left_name}</th>
                  <th>{selected.right_name}</th>
                </tr>
              </thead>
              <tbody>
                {(selected.rows || []).map((r, i) => (
                  <tr key={i}>
                    <td style={{ fontWeight: 700 }}>{r.criterion}</td>
                    <td style={{ color: r.winner === 'left' ? 'var(--green)' : 'var(--text)' }}>
                      {r.left}
                    </td>
                    <td style={{ color: r.winner === 'right' ? 'var(--green)' : 'var(--text)' }}>
                      {r.right}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        {/* Side-by-Side Code */}
        <div className="split-2" style={{ marginBottom: 18 }}>
          <div className="card-flat">
            <strong style={{ fontSize: 13, display: 'block', marginBottom: 8, color: 'var(--cyan)' }}>
              {selected.left_name} Example
            </strong>
            <pre className="code-panel mono">{selected.left_code}</pre>
          </div>
          <div className="card-flat">
            <strong style={{ fontSize: 13, display: 'block', marginBottom: 8, color: 'var(--accent-hover)' }}>
              {selected.right_name} Example
            </strong>
            <pre className="code-panel mono">{selected.right_code}</pre>
          </div>
        </div>

        {/* When to choose checklists */}
        <div className="split-2">
          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              When to Choose {selected.left_name}
            </strong>
            {(selected.choose_left || []).map((item, i) => (
              <div key={i} style={{ display: 'flex', gap: 8, fontSize: 13, color: 'var(--text-muted)', marginBottom: 6 }}>
                <CheckCircle2 size={15} color="var(--cyan)" style={{ flexShrink: 0, marginTop: 3 }} />
                <span>{item}</span>
              </div>
            ))}
          </div>

          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              When to Choose {selected.right_name}
            </strong>
            {(selected.choose_right || []).map((item, i) => (
              <div key={i} style={{ display: 'flex', gap: 8, fontSize: 13, color: 'var(--text-muted)', marginBottom: 6 }}>
                <CheckCircle2 size={15} color="var(--accent-hover)" style={{ flexShrink: 0, marginTop: 3 }} />
                <span>{item}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    );
  }

  const categories = ['all', 'Languages', 'Databases', 'APIs', 'Security', 'Go Concurrency'];

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Scale size={18} color="#f59e0b" /> Developer Tech Comparisons
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Side-by-side engineering tradeoffs across languages, databases, APIs, security, and concurrency.
          </div>
        </div>
      </div>

      <div className="card-flat" style={{ padding: 14, marginBottom: 18 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, alignItems: 'center' }}>
          <div style={{ position: 'relative', flex: '1 1 220px' }}>
            <Search
              size={15}
              color="var(--text-dim)"
              style={{ position: 'absolute', left: 11, top: '50%', transform: 'translateY(-50%)' }}
            />
            <input
              className="input"
              style={{ paddingLeft: 34 }}
              placeholder="Search Go vs PHP, MySQL, JWT..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {categories.map((cat) => (
              <button
                key={cat}
                type="button"
                className={`btn btn-sm ${category === cat ? 'btn-primary' : ''}`}
                onClick={() => setCategory(cat)}
              >
                {cat === 'all' ? 'All' : cat}
              </button>
            ))}
          </div>
        </div>
      </div>

      {loading ? (
        <PageLoader
          label="Loading comparisons"
          sublabel="Fetching side-by-side architecture benchmarks from MySQL..."
          variant="cards"
          count={3}
        />
      ) : items.length === 0 ? (
        <div className="card-flat" style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted)' }}>
          No comparisons match your search.
        </div>
      ) : (
        <div className="grid-cards">
          {items.map((c) => (
            <div
              key={c.id}
              className="tool-card"
              onClick={() => onNavigate({ page: 'comparison', slug: c.slug })}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                <span className="badge badge-accent">{c.category}</span>
                <ArrowRight size={15} color="var(--text-dim)" />
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                <span className="badge badge-cyan">{c.left_name}</span>
                <span style={{ fontSize: 11, color: 'var(--text-dim)', fontWeight: 700 }}>VS</span>
                <span className="badge badge-medium">{c.right_name}</span>
              </div>
              <div style={{ fontWeight: 700, fontSize: 15 }}>{c.title}</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{c.summary}</div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
