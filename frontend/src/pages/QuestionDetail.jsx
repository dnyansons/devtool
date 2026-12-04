import React, { useEffect, useState } from 'react';
import {
  ArrowLeft,
  Bookmark,
  CheckCircle2,
  Play,
  Lightbulb,
  Eye,
  RotateCcw,
  Save,
  AlertTriangle,
} from 'lucide-react';
import { api } from '../api/client';
import MarkdownLite from '../components/MarkdownLite';
import { InlineSpinner, PageLoader } from '../components/Loader';

export default function QuestionDetail({ slug, onNavigate, onStatsChange }) {
  const [q, setQ] = useState(null);
  const [loading, setLoading] = useState(true);
  const [code, setCode] = useState('');
  const [selectedOpt, setSelectedOpt] = useState('');
  const [notes, setNotes] = useState('');
  const [showHints, setShowHints] = useState(false);
  const [showSolution, setShowSolution] = useState(false);
  const [running, setRunning] = useState(false);
  const [runResult, setRunResult] = useState(null);
  const [noteSaved, setNoteSaved] = useState(false);

  const load = async () => {
    setLoading(true);
    try {
      const data = await api.getQuestion(slug);
      setQ(data);
      setCode(data.progress?.user_code || data.starter_code || '');
      setNotes(data.progress?.notes || '');
      setShowSolution(false);
      setShowHints(false);
      setRunResult(null);
      setSelectedOpt('');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, [slug]);

  if (loading) {
    return (
      <PageLoader
        label="Loading question"
        sublabel="Preparing prompt, code editor & test cases..."
        variant="detail"
      />
    );
  }

  if (!q) {
    return (
      <div className="card-flat" style={{ padding: 32, textAlign: 'center' }}>
        Question not found.
      </div>
    );
  }

  const isRunnable = q.category === 'coding_challenge' || q.category === 'practical_exercise';
  const isPrediction = q.category === 'output_prediction';
  const isSolved = q.progress?.status === 'solved';
  const isBookmarked = q.progress?.bookmarked;

  const toggleSolved = async () => {
    const next = isSolved ? 'unsolved' : 'solved';
    await api.saveProgress(q.id, { status: next });
    setQ((prev) => ({ ...prev, progress: { ...prev.progress, status: next } }));
    onStatsChange?.();
  };

  const toggleBookmark = async () => {
    const next = !isBookmarked;
    await api.saveProgress(q.id, { bookmarked: next });
    setQ((prev) => ({ ...prev, progress: { ...prev.progress, bookmarked: next } }));
    onStatsChange?.();
  };

  const saveNotes = async () => {
    await api.saveProgress(q.id, { notes, user_code: code });
    setNoteSaved(true);
    setTimeout(() => setNoteSaved(false), 1500);
  };

  const handleRun = async () => {
    setRunning(true);
    setRunResult(null);
    try {
      const res = await api.runQuestion(q.id, {
        code,
        selected_option: selectedOpt,
      });
      setRunResult(res);
      if (res.passed) {
        setQ((prev) => ({ ...prev, progress: { ...prev.progress, status: 'solved' } }));
        setShowSolution(true);
      } else if (q.progress?.status === 'unsolved') {
        setQ((prev) => ({ ...prev, progress: { ...prev.progress, status: 'attempted' } }));
      }
      onStatsChange?.();
    } catch (e) {
      setRunResult({ passed: false, error: e.message });
    } finally {
      setRunning(false);
    }
  };

  return (
    <div>
      <div className="toolbar" style={{ marginBottom: 16 }}>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => onNavigate({ page: 'interview', category: q.category })}
        >
          <ArrowLeft size={14} /> Back to {q.category.replace('_', ' ')}
        </button>

        <div className="toolbar-group">
          <button type="button" className={`btn btn-sm ${isBookmarked ? 'btn-primary' : ''}`} onClick={toggleBookmark}>
            <Bookmark size={14} fill={isBookmarked ? 'currentColor' : 'none'} />
            <span>{isBookmarked ? 'Bookmarked' : 'Bookmark'}</span>
          </button>
          <button type="button" className={`btn btn-sm ${isSolved ? 'btn-success' : ''}`} onClick={toggleSolved}>
            <CheckCircle2 size={14} />
            <span>{isSolved ? 'Solved' : 'Mark Solved'}</span>
          </button>
        </div>
      </div>

      <div className={isRunnable ? 'split-2' : ''} style={{ alignItems: 'start' }}>
        {/* Left / Main specification pane */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div className="card-flat">
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 10 }}>
              <span className={`badge badge-${q.difficulty}`}>{q.difficulty}</span>
              <span className="badge badge-cyan">{q.language}</span>
              {(q.tags || []).map((t) => (
                <span key={t} className="badge badge-accent">#{t}</span>
              ))}
            </div>
            <h1 style={{ margin: '0 0 8px 0', fontSize: 18, fontWeight: 800 }}>{q.title}</h1>
            <MarkdownLite text={q.prompt} />

            {q.code_snippet && (
              <pre className="code-panel mono" style={{ marginTop: 14 }}>
                {q.code_snippet}
              </pre>
            )}

            {q.expected_output && (
              <div style={{ marginTop: 14 }}>
                <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 6 }}>
                  EXPECTED OUTPUT
                </div>
                <pre className="code-panel mono">{q.expected_output}</pre>
              </div>
            )}
          </div>

          {/* Output Prediction interactive MCQ */}
          {isPrediction && q.options?.length > 0 && (
            <div className="card-flat">
              <div style={{ fontSize: 14, fontWeight: 700, marginBottom: 10 }}>Select Predicted Output</div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                {q.options.map((opt) => {
                  const chosen = selectedOpt === opt.ID;
                  return (
                    <button
                      key={opt.ID}
                      type="button"
                      className="nav-item"
                      style={{
                        padding: '11px 14px',
                        border: chosen ? '1px solid var(--accent)' : '1px solid var(--border)',
                        background: chosen ? 'var(--accent-soft)' : 'var(--bg-subtle)',
                      }}
                      onClick={() => setSelectedOpt(opt.ID)}
                    >
                      <span className="mono" style={{ fontWeight: 600, color: 'var(--text)' }}>
                        <strong style={{ color: 'var(--accent-hover)', marginRight: 10 }}>{opt.ID}.</strong>
                        {opt.Label}
                      </span>
                    </button>
                  );
                })}
              </div>

              <div style={{ marginTop: 14, display: 'flex', gap: 10 }}>
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={!selectedOpt || running}
                  onClick={handleRun}
                >
                  {running ? <InlineSpinner size={14} /> : <Play size={14} />}
                  {running ? 'Checking...' : 'Check Prediction'}
                </button>
              </div>

              {runResult && (
                <div className={`alert ${runResult.passed ? 'alert-ok' : 'alert-err'}`} style={{ marginTop: 14 }}>
                  {runResult.passed ? <CheckCircle2 size={17} /> : <AlertTriangle size={17} />}
                  <span>
                    {runResult.passed
                      ? 'Correct prediction! Marked as Solved.'
                      : 'Not quite — review the step-by-step execution trace below.'}
                  </span>
                </div>
              )}
            </div>
          )}

          {/* Hints & Solution */}
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            {q.hints?.length > 0 && (
              <button type="button" className="btn btn-sm" onClick={() => setShowHints((v) => !v)}>
                <Lightbulb size={14} color="var(--amber)" /> {showHints ? 'Hide Hints' : 'Show Hints'}
              </button>
            )}
            <button type="button" className="btn btn-sm" onClick={() => setShowSolution((v) => !v)}>
              <Eye size={14} color="var(--cyan)" /> {showSolution ? 'Hide Answer & Explanation' : 'Reveal Answer & Explanation'}
            </button>
          </div>

          {showHints && q.hints?.length > 0 && (
            <div className="alert alert-info" style={{ flexDirection: 'column', gap: 6 }}>
              <strong>Hints</strong>
              {q.hints.map((h, i) => (
                <div key={i} style={{ fontSize: 13 }}>• {h}</div>
              ))}
            </div>
          )}

          {showSolution && (
            <div className="card-flat" style={{ borderColor: 'rgba(16, 185, 129, 0.35)' }}>
              <div style={{ fontSize: 13, fontWeight: 800, color: 'var(--green)', marginBottom: 10 }}>
                DETAILED EXPLANATION & REFERENCE SOLUTION
              </div>
              <MarkdownLite text={q.explanation} />
              {q.solution_code && (
                <div style={{ marginTop: 12 }}>
                  <div className="toolbar" style={{ marginBottom: 6 }}>
                    <span style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)' }}>REFERENCE CODE</span>
                    {isRunnable && (
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => setCode(q.solution_code)}
                      >
                        Load into Editor
                      </button>
                    )}
                  </div>
                  <pre className="code-panel mono">{q.solution_code}</pre>
                </div>
              )}
            </div>
          )}

          {/* Personal Notes */}
          <div className="card-flat">
            <div className="toolbar" style={{ marginBottom: 8 }}>
              <strong style={{ fontSize: 13 }}>Personal Interview Notes (Saved to MySQL)</strong>
              <button type="button" className="btn btn-sm" onClick={saveNotes}>
                <Save size={13} /> {noteSaved ? 'Saved!' : 'Save Notes'}
              </button>
            </div>
            <textarea
              className="textarea"
              style={{ minHeight: 90 }}
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="Write key takeaways, edge cases, or complexity notes..."
            />
          </div>
        </div>

        {/* Right pane: Interactive Code / SQL Runner */}
        {isRunnable && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            <div className="card-flat">
              <div className="toolbar" style={{ marginBottom: 10 }}>
                <strong style={{ fontSize: 13 }}>
                  {q.language === 'sql' ? 'MySQL Sandbox Query Editor' : `${q.language.toUpperCase()} Solution Editor`}
                </strong>
                <div className="toolbar-group">
                  <button
                    type="button"
                    className="btn btn-sm"
                    onClick={() => setCode(q.starter_code || '')}
                  >
                    <RotateCcw size={13} /> Reset
                  </button>
                  <button type="button" className="btn btn-sm btn-primary" disabled={running} onClick={handleRun}>
                    {running ? <InlineSpinner size={14} /> : <Play size={14} />}
                    {running ? 'Running...' : 'Run & Verify'}
                  </button>
                </div>
              </div>

              <textarea
                className="textarea mono"
                style={{ minHeight: 340, fontSize: 13 }}
                value={code}
                onChange={(e) => setCode(e.target.value)}
                spellCheck={false}
              />
            </div>

            {runResult && (
              <div className="card-flat">
                <div className={`alert ${runResult.passed ? 'alert-ok' : 'alert-err'}`} style={{ marginBottom: 12 }}>
                  {runResult.passed ? <CheckCircle2 size={17} /> : <AlertTriangle size={17} />}
                  <div style={{ flex: 1, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <strong>
                      {runResult.passed ? 'All Verification Checks Passed!' : 'Verification Failed'}
                    </strong>
                    <span className="mono" style={{ fontSize: 12 }}>{runResult.duration_ms} ms</span>
                  </div>
                </div>

                {runResult.error && (
                  <pre className="code-panel mono" style={{ color: '#fda4af', marginBottom: 10 }}>
                    {runResult.error}
                  </pre>
                )}

                <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 6 }}>
                  ACTUAL STDOUT / QUERY RESULT
                </div>
                <pre className="code-panel mono">{runResult.output || '(no output)'}</pre>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
