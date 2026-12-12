import React from 'react';
import { ShieldCheck, FileText, ArrowRight, Mail, ExternalLink } from 'lucide-react';
import { COMPANY_CONTACT } from '../data/catalog';
import SpaLink from '../components/SpaLink';

const LEGAL_DOCS = {
  privacy: {
    badge: 'PRIVACY POLICY',
    title: 'Privacy Policy & Data Handling',
    updated: 'December 12, 2026',
    intro:
      'Dnyansons operates a custom software & web engineering platform alongside free developer utilities, AI helpers, study guides, and interview prep modules. This policy explains what data is processed and stored when you browse our website or submit an inquiry.',
    sections: [
      {
        heading: '1. Developer Tools & Browser-First Processing',
        body: [
          'Utilities such as JSON/code formatting helpers, Diff Checker, Hash & HMAC Generator, UUID/Password Generator, and JSON-to-Code run primarily inside your browser or statelessly during a request. Do not paste production secrets, private healthcare PHI, or regulated credentials into any public tool.',
          'Optional saved presets ("Save Preset" via SnippetBar) and interview progress (bookmarks, solved status, personal notes) are associated with a randomly generated anonymous browser session identifier stored in localStorage and persisted in MySQL only for your workspace continuity.',
        ],
      },
      {
        heading: '2. Project Inquiries & Direct Contact',
        body: [
          'When you submit the Contact / Start a Project form, we collect your name, email address, company name, selected service/domain, preferred tech stack, timeline, and project message to respond to your software engineering inquiry.',
          'Submitted inquiries are stored in our MySQL database behind authenticated admin controls. We never sell or rent inquiry contact details to third parties.',
        ],
      },
      {
        heading: '3. Cookies, Local Storage & Advertising (Google AdSense)',
        body: [
          'Dnyansons uses browser localStorage to remember your theme preference (light or dark mode) and anonymous workspace session key. Our analytics endpoint tracks aggregate page views without storing raw personal profiles.',
          'We participate in Google AdSense (declared in /ads.txt). Third-party vendors, including Google, use cookies to serve ads based on a user’s prior visits to this website or other websites. Google’s use of advertising cookies enables it and its partners to serve ads based on your visit to Dnyansons and/or other sites on the Internet.',
          'You may opt out of personalized advertising by visiting Google Ads Settings (https://www.google.com/settings/ads) or aboutads.info.',
        ],
      },
      {
        heading: '4. Data Retention, Deletion & Contact',
        body: [
          `To request inspection, correction, or deletion of any project inquiry you submitted, please email ${COMPANY_CONTACT.email} or call ${COMPANY_CONTACT.phoneDisplay}.`,
        ],
      },
    ],
  },
  terms: {
    badge: 'TERMS OF SERVICE',
    title: 'Terms of Use & Engineering Service Terms',
    updated: 'December 12, 2026',
    intro:
      'By accessing Dnyansons free developer tools, learning materials, AI helpers, or engaging Dnyansons for custom software development, you agree to the terms outlined below.',
    sections: [
      {
        heading: '1. Free Developer Utilities & Learning Content',
        body: [
          'All online developer tools, study guides, comparisons, and programming interview questions are provided "as is" for educational, debugging, and software engineering productivity purposes.',
          'While outputs such as JSON validation, cryptographic hashes, regex matches, generated structs, and SQL sandboxes are verified carefully, you remain responsible for reviewing generated code or queries before running them in production systems.',
        ],
      },
      {
        heading: '2. Acceptable Use & Code Sandbox Limits',
        body: [
          'Automated scraping, denial-of-service attempts, rate-limit circumvention, or submitting malicious/abusive payloads to our live code execution sandbox or MySQL endpoints is strictly prohibited.',
          'Execution endpoints enforce strict payload, timeout, and request-rate limits to ensure reliable availability for all visitors.',
        ],
      },
      {
        heading: '3. Custom Software & Consulting Engagements',
        body: [
          'Any timeline estimates produced by interactive calculators or initial consultations are non-binding scoping guidance. Final deliverables, milestones, fees, and intellectual property ownership are governed by a signed Statement of Work (SOW).',
          'Under our standard client engineering agreements, clients receive full ownership of bespoke source code, schemas, and deployment configurations upon milestone completion.',
        ],
      },
      {
        heading: '4. Inquiries & Updates',
        body: [
          `We may update these terms as new modules or tools are released. Questions regarding these terms can be directed to ${COMPANY_CONTACT.email}.`,
        ],
      },
    ],
  },
};

export default function LegalPage({ mode = 'privacy', onNavigate }) {
  const isPrivacy = mode !== 'terms';
  const doc = isPrivacy ? LEGAL_DOCS.privacy : LEGAL_DOCS.terms;
  const Icon = isPrivacy ? ShieldCheck : FileText;

  return (
    <div className="company-container" style={{ paddingTop: 28, paddingBottom: 56 }}>
      <div className="hero-banner" style={{ marginBottom: 22 }}>
        <div>
          <div className="badge badge-accent" style={{ marginBottom: 10, display: 'inline-flex', alignItems: 'center', gap: 6 }}>
            <Icon size={12} /> {doc.badge}
          </div>
          <h1 className="company-h1" style={{ marginBottom: 8 }}>{doc.title}</h1>
          <p className="company-lead" style={{ marginBottom: 10 }}>{doc.intro}</p>
          <div style={{ fontSize: 12.5, color: 'var(--text-dim)' }}>
            Last updated: <strong>{doc.updated}</strong> · Operator: <strong>Dnyansons ({COMPANY_CONTACT.name.trim()})</strong>
          </div>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, minWidth: 210 }}>
          <SpaLink
            route={{ page: isPrivacy ? 'terms' : 'privacy-policy' }}
            onNavigate={onNavigate}
            className="btn btn-sm"
            style={{ textDecoration: 'none' }}
          >
            {isPrivacy ? 'Read Terms of Service' : 'Read Privacy Policy'} <ArrowRight size={13} />
          </SpaLink>
          <a href="/ads.txt" target="_blank" rel="noreferrer" className="btn btn-sm" style={{ textDecoration: 'none' }}>
            <ExternalLink size={13} /> View /ads.txt
          </a>
          <SpaLink
            route={{ page: 'contact' }}
            onNavigate={onNavigate}
            className="btn btn-primary btn-sm"
            style={{ textDecoration: 'none' }}
          >
            <Mail size={13} /> Contact Us
          </SpaLink>
        </div>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        {doc.sections.map((sec) => (
          <section key={sec.heading} className="service-card" style={{ gap: 10 }}>
            <h2 style={{ margin: 0, fontSize: 15.5, fontWeight: 800, color: 'var(--text)' }}>{sec.heading}</h2>
            {sec.body.map((para, idx) => (
              <p key={idx} style={{ margin: 0, fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.7 }}>
                {para}
              </p>
            ))}
          </section>
        ))}
      </div>
    </div>
  );
}
