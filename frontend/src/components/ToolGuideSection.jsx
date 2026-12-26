import React from 'react';
import { BookOpen, CheckCircle2, HelpCircle, Scale, ShieldCheck, Terminal, ArrowRight } from 'lucide-react';
import { TOOL_GUIDES } from '../data/toolGuides';
import { DEVELOPER_TOOLS, AI_TOOLS, INTERVIEW_CATEGORIES } from '../data/catalog';
import SpaLink from './SpaLink';

export default function ToolGuideSection({ toolId, onNavigate }) {
  const guide = TOOL_GUIDES[toolId];
  if (!guide) return null;

  const toolMeta =
    DEVELOPER_TOOLS.find((t) => t.id === toolId) ||
    AI_TOOLS.find((t) => t.id === toolId);
  const relatedCat = INTERVIEW_CATEGORIES.find((c) => c.id === guide.relatedInterviewCategory);

  return (
    <article
      aria-label={`${toolMeta?.name || 'Tool'} Documentation`}
      style={{ marginTop: 22, display: 'flex', flexDirection: 'column', gap: 16 }}
    >
      <div className="card-flat">
        <div className="badge badge-accent" style={{ marginBottom: 8 }}>
          <BookOpen size={12} /> ENGINEERING GUIDE &amp; REFERENCE
        </div>
        <h2 style={{ margin: '0 0 10px 0', fontSize: 16.5, fontWeight: 800 }}>
          How {toolMeta?.name || 'This Tool'} Works
        </h2>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          {guide.overview.map((para, idx) => (
            <p key={idx} style={{ margin: 0, fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.7 }}>
              {para}
            </p>
          ))}
        </div>
      </div>

      <div className="split-2">
        <section className="card-flat">
          <h3 style={{ margin: '0 0 10px 0', fontSize: 15, fontWeight: 800 }}>
            Common Engineering Use Cases
          </h3>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {guide.useCases.map((item) => (
              <div key={item} style={{ display: 'flex', alignItems: 'flex-start', gap: 8, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                <CheckCircle2 size={14} color="var(--green)" style={{ flexShrink: 0, marginTop: 3 }} />
                <span>{item}</span>
              </div>
            ))}
          </div>
        </section>

        <section className="card-flat">
          <h3 style={{ margin: '0 0 10px 0', fontSize: 15, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 7 }}>
            <ShieldCheck size={16} color="var(--cyan)" /> Data Handling &amp; Security Note
          </h3>
          <p style={{ margin: '0 0 12px 0', fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.65 }}>
            {guide.privacyNote}
          </p>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            <SpaLink route={{ page: 'privacy-policy' }} onNavigate={onNavigate} className="btn btn-sm" style={{ textDecoration: 'none' }}>
              Privacy Policy <ArrowRight size={13} />
            </SpaLink>
            <SpaLink route={{ page: 'terms' }} onNavigate={onNavigate} className="btn btn-sm" style={{ textDecoration: 'none' }}>
              Terms of Use <ArrowRight size={13} />
            </SpaLink>
          </div>
        </section>
      </div>

      <section className="card-flat">
        <h3 style={{ margin: '0 0 12px 0', fontSize: 15, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 7 }}>
          <HelpCircle size={16} color="var(--accent-hover)" /> Frequently Asked Questions
        </h3>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          {guide.faqs.map((faq) => (
            <div key={faq.q} style={{ paddingBottom: 10, borderBottom: '1px solid var(--border)' }}>
              <div style={{ fontWeight: 700, fontSize: 13.5, marginBottom: 4, color: 'var(--text)' }}>{faq.q}</div>
              <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.6 }}>{faq.a}</p>
            </div>
          ))}
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 14 }}>
          {guide.relatedStudySlug && (
            <SpaLink
              route={{ page: 'study-detail', slug: guide.relatedStudySlug }}
              onNavigate={onNavigate}
              className="btn btn-sm"
              style={{ textDecoration: 'none' }}
            >
              <BookOpen size={13} color="var(--green)" /> Related Study Guide
            </SpaLink>
          )}
          {guide.relatedComparisonSlug && (
            <SpaLink
              route={{ page: 'comparison', slug: guide.relatedComparisonSlug }}
              onNavigate={onNavigate}
              className="btn btn-sm"
              style={{ textDecoration: 'none' }}
            >
              <Scale size={13} color="#f59e0b" /> Tech Comparison
            </SpaLink>
          )}
          {relatedCat && (
            <SpaLink
              route={{ page: 'interview', category: relatedCat.id }}
              onNavigate={onNavigate}
              className="btn btn-sm"
              style={{ textDecoration: 'none' }}
            >
              <Terminal size={13} color="var(--cyan)" /> {relatedCat.shortName}
            </SpaLink>
          )}
        </div>
      </section>
    </article>
  );
}
