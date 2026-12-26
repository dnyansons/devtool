import React from 'react';
import { ShieldCheck, FileText, ArrowRight, Mail, ExternalLink } from 'lucide-react';
import { COMPANY_CONTACT } from '../data/catalog';
import SpaLink from '../components/SpaLink';

const LEGAL_DOCS = {
  privacy: {
    badge: 'PRIVACY POLICY',
    title: 'Privacy Policy, Cookies & AdSense Disclosure',
    updated: 'December 26, 2026',
    intro:
      'Dnyansons operates a software engineering studio alongside free developer utilities, AI code/SQL analysis tools, study guides, and interview prep modules at dnyansons.com. This Privacy Policy explains what information is processed when you visit our website, use our online utilities, or submit a project inquiry.',
    sections: [
      {
        heading: '1. Developer Tools, AI Utilities & Browser-First Processing',
        body: [
          'Utilities such as JSON Formatter, Base64 Codec, JWT Decoder, SQL Formatter, Diff Checker, Hash & HMAC Generator, UUID/Password Generator, and JSON-to-Code process sample inputs statelessly in your browser or during a single API request. Please do not paste production credentials, private customer data, or regulated healthcare/financial records into any public online tool.',
          'When you use the AI Code Explainer, AI SQL Generator, or AI SQL Optimizer, optional third-party API keys you supply are forwarded solely for that individual request and are never stored on disk or in our database.',
          'Optional saved presets ("Save Preset" via SnippetBar) and interview practice progress (bookmarks, solved status, personal notes) are keyed by a random anonymous browser identifier stored in localStorage and persisted in MySQL solely for your workspace continuity.',
        ],
      },
      {
        heading: '2. Project Inquiries & Direct Contact Information',
        body: [
          'When you submit the Contact / Start a Project form, we collect the name, email address, company name (optional), service selection, preferred stack, timeline, and project message you voluntarily provide so our team can respond to your inquiry.',
          'Inquiries are stored in our MySQL database behind authenticated admin access controls. We never sell, rent, or trade contact details with third parties.',
        ],
      },
      {
        heading: '3. Cookies, Advertising (Google AdSense) & Personalized Ad Choices',
        body: [
          'Dnyansons uses browser localStorage to remember your light/dark theme preference and anonymous workspace session identifier.',
          'We participate in Google AdSense (authorized via /ads.txt). Third-party vendors, including Google, use cookies to serve ads based on a user’s prior visits to dnyansons.com or other websites on the Internet.',
          'Google’s use of advertising cookies enables it and its partners to serve ads to you based on your visit to Dnyansons and/or other sites across the web. Where required by law (including the EEA, UK, and applicable US state privacy frameworks), Google’s consent management tools allow you to manage or withdraw consent.',
          'You can opt out of personalized advertising at any time by visiting Google Ads Settings, or opt out of third-party vendors’ use of cookies for personalized advertising by visiting aboutads.info. You may also disable or clear cookies directly in your browser settings.',
        ],
        links: [
          { label: 'Google Ads Settings (Opt Out)', href: 'https://adssettings.google.com/' },
          { label: 'AboutAds Choices (aboutads.info)', href: 'https://www.aboutads.info/choices/' },
          { label: 'How Google Uses Data & Cookies', href: 'https://policies.google.com/technologies/partner-sites' },
        ],
      },
      {
        heading: '4. Analytics & Server Logs',
        body: [
          'We record aggregate page view counts and basic HTTP operational logs to monitor site reliability, prevent abuse, and understand which tutorials or tools are most helpful. Aggregate analytics do not build personal advertising profiles.',
        ],
      },
      {
        heading: '5. Data Retention, User Rights & Contact',
        body: [
          `You may request access to, correction of, or deletion of any project inquiry you submitted at any time by emailing ${COMPANY_CONTACT.email} or calling ${COMPANY_CONTACT.phoneDisplay}.`,
        ],
      },
    ],
  },
  terms: {
    badge: 'TERMS OF SERVICE',
    title: 'Terms of Use, Content Policy & Service Disclaimer',
    updated: 'December 26, 2026',
    intro:
      'By accessing Dnyansons free developer utilities, study material, technical comparisons, coding sandboxes, or engaging Dnyansons for custom software development, you agree to the terms and policies below.',
    sections: [
      {
        heading: '1. Original Educational Content & Editorial Standards',
        body: [
          'All study guides, technology comparisons, tool guides, and interview walkthroughs published on Dnyansons are original technical materials authored and reviewed by our software engineering team for developer education and practical reference.',
          'All free developer utilities, study guides, comparisons, and interview questions are provided "as is" without warranty. You remain responsible for reviewing and testing generated code, regex patterns, or SQL queries before applying them to production systems.',
        ],
      },
      {
        heading: '2. Acceptable Use & Code Sandbox Limits',
        body: [
          'Automated scraping, denial-of-service attempts, rate-limit circumvention, or submitting abusive payloads to our live code execution sandbox or MySQL endpoints is strictly prohibited.',
          'Execution endpoints enforce strict payload size, query-type, timeout, and request-rate limits to ensure safe and reliable availability for all visitors.',
        ],
      },
      {
        heading: '3. Custom Software & Consulting Engagements',
        body: [
          'Timeline estimates produced by interactive scope calculators or initial consultations are non-binding scoping guidance. Final deliverables, milestones, fees, and intellectual property ownership are governed by a signed Statement of Work (SOW).',
          'Under our standard client engineering agreements, clients receive full ownership of bespoke source code, schemas, and deployment configurations upon milestone completion.',
        ],
      },
      {
        heading: '4. Advertising, External Links & Contact',
        body: [
          'Public content pages may display advertisements served via Google AdSense in compliance with Google AdSense Program Policies. External links to official documentation or opt-out pages are provided for user convenience; we are not responsible for external site content.',
          `Questions regarding these terms, copyright notices, or site policies may be sent to ${COMPANY_CONTACT.email} or via our Contact page.`,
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
            Last updated: <strong>{doc.updated}</strong> · Publisher: <strong>Dnyansons ({COMPANY_CONTACT.email})</strong>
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
            route={{ page: 'about' }}
            onNavigate={onNavigate}
            className="btn btn-sm"
            style={{ textDecoration: 'none' }}
          >
            About Dnyansons <ArrowRight size={13} />
          </SpaLink>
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
            {sec.links && sec.links.length > 0 && (
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 4 }}>
                {sec.links.map((lnk) => (
                  <a
                    key={lnk.href}
                    href={lnk.href}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="btn btn-sm"
                    style={{ textDecoration: 'none' }}
                  >
                    <ExternalLink size={12} /> {lnk.label}
                  </a>
                ))}
              </div>
            )}
          </section>
        ))}
      </div>
    </div>
  );
}
