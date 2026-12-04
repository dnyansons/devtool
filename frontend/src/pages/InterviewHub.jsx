import React, { useEffect, useState } from 'react';
import { Search, Bookmark, CheckCircle2, Circle, Clock, ArrowRight } from 'lucide-react';
import { api } from '../api/client';
import { INTERVIEW_CATEGORIES } from '../data/catalog';
import { PageLoader } from '../components/Loader';

export default function InterviewHub({ category, onNavigate, onStatsChange }) {
  const [questions, setQuestions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [difficulty, setDifficulty] = useState('all');
  const [language, setLanguage] = useState('all');
  const [statusFilter, setStatusFilter] = useState('all');
  const [onlyBookmarked, setOnlyBookmarked] = useState(false);

  const meta = INTERVIEW_CATEGORIES.find((c) => c.id === category) || INTERVIEW_CATEGORIES[0];

  useEffect(() => {
    setLanguage('all');
  }, [category]);

  const load = async () => {
    setLoading(true);
    try {
      const res = await api.listQuestions({
        category,
        difficulty,
        language,
        search,
        status: statusFilter,
        bookmarked: onlyBookmarked ? 'true' : '',
      });
      setQuestions(res.questions || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const t = setTimeout(load, 120);
    return () => clearTimeout(t);
  }, [category, difficulty, language, search, statusFilter, onlyBookmarked]);

  const toggleBookmark = async (e, q) => {
    e.stopPropagation();
    const next = !q.progress?.bookmarked;
    await api.saveProgress(q.id, { bookmarked: next });
    load();
    onStatsChange?.();
  };

  return (
    <div>
      <div className="toolbar" style={{ marginBottom: 18 }}>
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
            <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800 }}>{meta.name}</h1>
            <span className="badge" style={{ background: `${meta.accent}22`, color: meta.accent }}>
              {questions.length} items
            </span>
          </div>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>{meta.description}</div>
        </div>
      </div>

      {/* Category tabs */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 16 }}>
        {INTERVIEW_CATEGORIES.map((c) => (
          <button
            key={c.id}
            type="button"
            className={`btn btn-sm ${c.id === category ? 'btn-primary' : ''}`}
            onClick={() => onNavigate({ page: 'interview', category: c.id })}
          >
            {c.shortName}
          </button>
        ))}
      </div>

      {/* Filter bar */}
      <div className="card-flat" style={{ padding: 14, marginBottom: 18 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, alignItems: 'center' }}>
          <div style={{ position: 'relative', flex: '1 1 200px', minWidth: 0 }}>
            <Search
              size={15}
              color="var(--text-dim)"
              style={{ position: 'absolute', left: 11, top: '50%', transform: 'translateY(-50%)' }}
            />
            <input
              className="input"
              style={{ paddingLeft: 34 }}
              placeholder="Search title, summary, or tags..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          <select className="select interview-filter-select" style={{ flex: '1 1 130px', maxWidth: 160 }} value={difficulty} onChange={(e) => setDifficulty(e.target.value)}>
            <option value="all">All Difficulty</option>
            <option value="easy">Easy</option>
            <option value="medium">Medium</option>
            <option value="hard">Hard</option>
          </select>

          {(category === 'coding_challenge' || category === 'output_prediction' || category === 'practical_exercise') && (
            <select className="select interview-filter-select" style={{ flex: '1 1 130px', maxWidth: 160 }} value={language} onChange={(e) => setLanguage(e.target.value)}>
              <option value="all">All Languages</option>
              <option value="go">Go</option>
              <option value="php">PHP</option>
              <option value="sql">SQL</option>
              <option value="nodejs">Node.js / JS</option>
              <option value="react">React JS</option>
            </select>
          )}

          <select className="select interview-filter-select" style={{ flex: '1 1 130px', maxWidth: 160 }} value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
            <option value="all">All Status</option>
            <option value="unsolved">Unsolved</option>
            <option value="attempted">Attempted</option>
            <option value="solved">Solved</option>
          </select>

          <button
            type="button"
            className={`btn btn-sm ${onlyBookmarked ? 'btn-primary' : ''}`}
            onClick={() => setOnlyBookmarked((v) => !v)}
          >
            <Bookmark size={14} /> Bookmarked
          </button>
        </div>
      </div>

      {loading ? (
        <PageLoader
          label="Loading interview questions"
          sublabel="Fetching challenges and progress from MySQL..."
          variant="list"
          count={4}
        />
      ) : questions.length === 0 ? (
        <div className="card-flat" style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted)' }}>
          No questions match the current filters.
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          {questions.map((q) => {
            const st = q.progress?.status || 'unsolved';
            const bm = q.progress?.bookmarked;
            return (
              <div
                key={q.id}
                className="tool-card"
                style={{ padding: 16 }}
                onClick={() => onNavigate({ page: 'question', slug: q.slug, category: q.category })}
              >
                <div className="question-card-row">
                  <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10, minWidth: 0, flex: '1 1 240px' }}>
                    {st === 'solved' ? (
                      <CheckCircle2 size={18} color="var(--green)" style={{ flexShrink: 0, marginTop: 2 }} />
                    ) : st === 'attempted' ? (
                      <Clock size={18} color="var(--amber)" style={{ flexShrink: 0, marginTop: 2 }} />
                    ) : (
                      <Circle size={18} color="var(--text-dim)" style={{ flexShrink: 0, marginTop: 2 }} />
                    )}
                    <div style={{ minWidth: 0 }}>
                      <div style={{ fontWeight: 700, fontSize: 15 }}>{q.title}</div>
                      <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 2 }}>{q.summary}</div>
                    </div>
                  </div>

                  <div className="question-card-meta">
                    <span className={`badge badge-${q.difficulty}`}>{q.difficulty}</span>
                    <span className="badge badge-cyan">{q.language}</span>
                    <button
                      type="button"
                      className="btn btn-sm btn-ghost"
                      onClick={(e) => toggleBookmark(e, q)}
                      title="Toggle bookmark"
                    >
                      <Bookmark size={15} fill={bm ? '#f59e0b' : 'none'} color={bm ? '#f59e0b' : 'var(--text-dim)'} />
                    </button>
                    <ArrowRight size={15} color="var(--text-dim)" />
                  </div>
                </div>

                {q.tags?.length > 0 && (
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    {q.tags.map((t) => (
                      <span
                        key={t}
                        style={{
                          fontSize: 11,
                          padding: '2px 8px',
                          borderRadius: 6,
                          background: 'var(--bg-subtle)',
                          border: '1px solid var(--border)',
                          color: 'var(--text-dim)',
                        }}
                      >
                        #{t}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
