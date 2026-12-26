import React from 'react';
import { Sparkles, FileCode2, Wand2, Gauge, ArrowRight, ShieldCheck, BookOpen } from 'lucide-react';
import { AI_TOOLS } from '../data/catalog';
import SpaLink from '../components/SpaLink';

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

      <div className="grid-cards" style={{ marginBottom: 24 }}>
        {AI_TOOLS.map((tool) => {
          const Icon = ICONS[tool.id] || Sparkles;
          return (
            <SpaLink
              key={tool.id}
              route={{ page: 'ai-tool', id: tool.id }}
              onNavigate={onNavigate}
              className="tool-card"
              style={{ textDecoration: 'none', color: 'inherit' }}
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
            </SpaLink>
          );
        })}
      </div>

      <section className="card-flat" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div className="badge badge-cyan" style={{ width: 'fit-content' }}>
          <ShieldCheck size={12} /> DETERMINISTIC AST + LIVE SANDBOX
        </div>
        <h2 style={{ margin: 0, fontSize: 16, fontWeight: 800 }}>
          Built for Real Engineering Workflows Without Mandatory API Keys
        </h2>
        <p style={{ margin: 0, fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.7 }}>
          Unlike wrappers that fail without a paid third-party token, every Dnyansons AI utility includes a built-in
          static analyzer written in Go. Code Explainer parses Go abstract syntax trees and language idioms directly,
          while SQL Generator and SQL Optimizer inspect your CREATE TABLE DDL, rewrite non-sargable predicates, suggest
          leftmost-prefix composite indexes, and execute read-only SELECT and EXPLAIN checks against an isolated MySQL
          sandbox.
        </p>
        <p style={{ margin: 0, fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.7 }}>
          If you choose to supply an optional OpenAI-compatible API key for narrative explanations, the key is used only
          for that single request and never stored on disk or logged. For deeper architectural patterns, explore our
          engineering study guides and database comparisons below.
        </p>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 4 }}>
          <SpaLink
            route={{ page: 'study-detail', slug: 'mysql-indexing-and-explain-tuning' }}
            onNavigate={onNavigate}
            className="btn btn-sm"
            style={{ textDecoration: 'none' }}
          >
            <BookOpen size={13} color="var(--green)" /> MySQL Indexing &amp; EXPLAIN Guide
          </SpaLink>
          <SpaLink
            route={{ page: 'tools-hub' }}
            onNavigate={onNavigate}
            className="btn btn-sm"
            style={{ textDecoration: 'none' }}
          >
            Browse All Developer Utilities <ArrowRight size={13} />
          </SpaLink>
        </div>
      </section>
    </div>
  );
}

