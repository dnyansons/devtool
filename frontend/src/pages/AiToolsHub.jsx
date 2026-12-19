import React from 'react';
import { Sparkles, FileCode2, Wand2, Gauge, ArrowRight } from 'lucide-react';
import { AI_TOOLS } from '../data/catalog';

const ICONS = {
  'explain-code': FileCode2,
  'sql-generator': Wand2,
  'sql-optimizer': Gauge,
};

export default function AiToolsHub({ onNavigate }) {
  return (
    <div>
      <section className="hero-banner">
        <div>
          <div className="badge badge-accent" style={{ marginBottom: 10 }}>
            <Sparkles size={12} /> AI Developer Suite
          </div>
          <h1 className="hero-title">AI Tools for Code &amp; SQL</h1>
          <p className="hero-desc">
            Inspect unfamiliar Go, PHP, SQL, or JavaScript snippets using Go AST static analysis, turn plain-English
            questions into SQL, or optimize slow SQL queries with composite CREATE INDEX recommendations and live MySQL
            EXPLAIN plans.
          </p>
        </div>
      </section>

      <div className="grid-cards">
        {AI_TOOLS.map((tool) => {
          const Icon = ICONS[tool.id] || Sparkles;
          return (
            <div
              key={tool.id}
              className="tool-card"
              onClick={() => onNavigate({ page: 'ai-tool', id: tool.id })}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div
                  className="icon-box"
                  style={{ background: `${tool.accent}22`, border: `1px solid ${tool.accent}44` }}
                >
                  <Icon size={18} color={tool.accent} />
                </div>
                <ArrowRight size={15} color="var(--text-dim)" />
              </div>
              <div style={{ fontWeight: 700, fontSize: 16 }}>{tool.name}</div>
              <div style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>{tool.tagline}</div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
