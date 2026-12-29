import React from 'react';
import { MessageSquare, MessageCircle, Phone, Mail, ArrowRight, Wrench, BookOpen, Terminal, Building2 } from 'lucide-react';
import ChatbotPanel from '../components/ChatbotPanel';
import { api } from '../api/client';
import { COMPANY_CONTACT } from '../data/catalog';

const QUICK_TOPICS = [
  {
    title: 'Software & Web Services',
    prompt: 'What web and application software services does Dnyansons provide?',
  },
  {
    title: 'MVP Timeline & Engagement',
    prompt: 'What is the timeline and pricing model for building an MVP?',
  },
  {
    title: 'Choose a Tech Stack',
    prompt: 'Which tech stack do you recommend between React, Go, PHP, and Node.js?',
  },
  {
    title: 'Free Tools & Study Material',
    prompt: 'Show me the developer tools, study material, and interview prep sections.',
  },
];

export default function ChatbotPage({ messages, setMessages, onNavigate }) {
  const triggerQuickPrompt = async (promptText) => {
    const nextHistory = [...messages, { role: 'user', text: promptText }];
    setMessages(nextHistory);
    try {
      const res = await api.sendChat({
        message: promptText,
        history: nextHistory.slice(-8).map((m) => ({ role: m.role, text: m.text })),
      });
      setMessages((prev) => [
        ...prev,
        {
          role: 'bot',
          text: res.reply,
          suggestions: res.suggestions || [],
          actions: res.actions || [],
        },
      ]);
    } catch {
      setMessages((prev) => [
        ...prev,
        {
          role: 'bot',
          text: 'Unable to reach the assistant API right now. Please try the direct links on the left.',
          suggestions: [],
          actions: [{ label: 'Contact Us', route: '/contact' }],
        },
      ]);
    }
  };

  return (
    <div className="company-container">
      <section className="company-hero" style={{ paddingBottom: 16 }}>
        <div className="hero-banner" style={{ marginBottom: 0 }}>
          <div>
            <div className="badge badge-accent" style={{ marginBottom: 10 }}>
              <MessageSquare size={12} /> Dnyansons Interactive Assistant
            </div>
            <h1 className="company-h1">
              Ask About <span className="text-gradient">Services, Tech Stacks</span>, or Ecosystem Tools
            </h1>
            <p className="company-lead" style={{ marginBottom: 0 }}>
              Get instant answers on project timelines, software capabilities, or jump directly to our free tools, study
              guides, and interview challenges.
            </p>
          </div>
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => onNavigate({ page: 'contact' })}
          >
            Go to Contact Form <ArrowRight size={15} />
          </button>
        </div>
      </section>

      <section className="company-section" style={{ paddingTop: 8, paddingBottom: 56 }}>
        <div className="chatbot-page-grid">
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            <div className="card-flat">
              <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
                Quick Conversation Starters
              </strong>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                {QUICK_TOPICS.map((topic) => (
                  <button
                    key={topic.title}
                    type="button"
                    className="nav-item"
                    style={{
                      background: 'var(--bg-subtle)',
                      border: '1px solid var(--border)',
                      padding: '10px 12px',
                    }}
                    onClick={() => triggerQuickPrompt(topic.prompt)}
                  >
                    <span style={{ fontWeight: 600, color: 'var(--text)' }}>{topic.title}</span>
                    <ArrowRight size={13} color="var(--text-dim)" />
                  </button>
                ))}
              </div>
            </div>

            <div className="card-flat">
              <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
                Direct Destinations
              </strong>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                <button type="button" className="nav-item" onClick={() => onNavigate({ page: 'services' })}>
                  <span className="nav-item-left">
                    <Building2 size={15} color="var(--accent-hover)" />
                    <span>Services &amp; Engagement Models</span>
                  </span>
                </button>
                <button type="button" className="nav-item" onClick={() => onNavigate({ page: 'tools-hub' })}>
                  <span className="nav-item-left">
                    <Wrench size={15} color="var(--cyan)" />
                    <span>Developer Tools Hub</span>
                  </span>
                </button>
                <button type="button" className="nav-item" onClick={() => onNavigate({ page: 'study' })}>
                  <span className="nav-item-left">
                    <BookOpen size={15} color="var(--green)" />
                    <span>Study Material &amp; Cheatsheets</span>
                  </span>
                </button>
                <button
                  type="button"
                  className="nav-item"
                  onClick={() => onNavigate({ page: 'interview', category: 'go' })}
                >
                  <span className="nav-item-left">
                    <Terminal size={15} color="#f59e0b" />
                    <span>Interview Prep Sandbox</span>
                  </span>
                </button>
              </div>
            </div>

            <div className="card-flat" style={{ borderColor: 'rgba(37, 211, 102, 0.32)' }}>
              <strong style={{ fontSize: 14, display: 'block', marginBottom: 4 }}>
                Talk Directly With Us
              </strong>
              <div style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 4 }}>
                <strong style={{ color: 'var(--text)' }}>{COMPANY_CONTACT.name}</strong> ·{' '}
                <a href={COMPANY_CONTACT.phoneHref} className="mono" style={{ color: 'var(--cyan)', textDecoration: 'none' }}>
                  +91 8459504084
                </a>
                {' / '}
                <a href={COMPANY_CONTACT.secondaryPhoneHref} className="mono" style={{ color: 'var(--cyan)', textDecoration: 'none' }}>
                  {COMPANY_CONTACT.secondaryPhoneDisplay}
                </a>
              </div>
              <div style={{ fontSize: 12.5, marginBottom: 10 }}>
                <a
                  href={COMPANY_CONTACT.emailHref}
                  className="mono"
                  style={{ color: 'var(--accent-hover)', textDecoration: 'none', fontWeight: 600 }}
                >
                  {COMPANY_CONTACT.email}
                </a>
              </div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                <a
                  href={COMPANY_CONTACT.whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-sm btn-whatsapp"
                >
                  <MessageCircle size={14} /> WhatsApp Chat
                </a>
                <a
                  href={COMPANY_CONTACT.phoneHref}
                  className="btn btn-sm"
                  style={{ textDecoration: 'none' }}
                >
                  <Phone size={14} color="var(--cyan)" /> Call
                </a>
                <a
                  href={COMPANY_CONTACT.emailHref}
                  className="btn btn-sm"
                  style={{ textDecoration: 'none' }}
                >
                  <Mail size={14} color="var(--accent-hover)" /> Email
                </a>
              </div>
            </div>
          </div>

          <div className="card chatbot-main-col chatbot-page-card">
            <ChatbotPanel
              messages={messages}
              setMessages={setMessages}
              onNavigate={onNavigate}
            />
          </div>
        </div>
      </section>
    </div>
  );
}
