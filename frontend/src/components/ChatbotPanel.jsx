import React, { useEffect, useRef, useState } from 'react';
import { Bot, Send, RotateCcw, ArrowRight, Maximize2, X, Sparkles, MessageCircle, Mail } from 'lucide-react';
import { api } from '../api/client';
import { parsePathToRoute } from '../utils/seoRouter';
import { COMPANY_CONTACT } from '../data/catalog';

export const INITIAL_CHAT_MESSAGES = [
  {
    role: 'bot',
    text: `Hi! I am the Dnyansons Assistant. Ask me about our custom web & application software services, timelines, email ${COMPANY_CONTACT.email}, or reach ${COMPANY_CONTACT.name} directly at ${COMPANY_CONTACT.phoneDisplay} (Call / WhatsApp).`,
    suggestions: [
      'What services does Dnyansons offer?',
      'Show 15+ yrs case studies & estimator',
      'How do I chat on WhatsApp with Dnyansons Team?',
      'What is the timeline and pricing for an MVP?',
      'Show me Study Material & Developer Tools',
    ],
    actions: [
      { label: 'WhatsApp Chat', href: COMPANY_CONTACT.whatsappUrl },
      { label: `Email ${COMPANY_CONTACT.email}`, href: COMPANY_CONTACT.emailHref },
      { label: 'View Services', route: '/services' },
      { label: 'Contact Form', route: '/contact' },
    ],
  },
];

export default function ChatbotPanel({
  messages,
  setMessages,
  onNavigate,
  onClose,
  onExpandFullPage,
  compact = false,
}) {
  const [input, setInput] = useState('');
  const [sending, setSending] = useState(false);
  const bottomRef = useRef(null);

  useEffect(() => {
    if (bottomRef.current) {
      bottomRef.current.scrollIntoView({ behavior: 'smooth' });
    }
  }, [messages, sending]);

  const sendMessage = async (rawText) => {
    const text = (rawText !== undefined ? rawText : input).trim();
    if (!text || sending) return;

    const nextHistory = [...messages, { role: 'user', text }];
    setMessages(nextHistory);
    if (rawText === undefined) setInput('');
    setSending(true);

    try {
      const res = await api.sendChat({
        message: text,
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
    } catch (err) {
      setMessages((prev) => [
        ...prev,
        {
          role: 'bot',
          text: `You can reach ${COMPANY_CONTACT.name} directly at ${COMPANY_CONTACT.phoneDisplay} via Call or WhatsApp, email ${COMPANY_CONTACT.email}, or open our Services and Tools pages below.`,
          suggestions: [],
          actions: [
            { label: 'WhatsApp Chat', href: COMPANY_CONTACT.whatsappUrl },
            { label: `Email ${COMPANY_CONTACT.email}`, href: COMPANY_CONTACT.emailHref },
            { label: 'Services', route: '/services' },
            { label: 'Contact Form', route: '/contact' },
          ],
        },
      ]);
    } finally {
      setSending(false);
    }
  };

  const handleActionClick = (actionRoute) => {
    onNavigate(parsePathToRoute(actionRoute));
    if (onClose) onClose();
  };

  return (
    <div className="chatbot-panel">
      <div className="chatbot-header">
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div
            className="icon-box"
            style={{
              width: 34,
              height: 34,
              background: 'var(--accent-soft)',
              border: '1px solid rgba(99, 102, 241, 0.35)',
            }}
          >
            <Bot size={17} color="var(--accent-hover)" />
          </div>
          <div>
            <div style={{ fontWeight: 700, fontSize: 13.5, display: 'flex', alignItems: 'center', gap: 6 }}>
              Dnyansons Assistant <Sparkles size={12} color="var(--cyan)" />
            </div>
            <div style={{ fontSize: 11, color: 'var(--green)', fontWeight: 600 }}>
              Online · Or WhatsApp {COMPANY_CONTACT.phoneDisplay}
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
          <a
            href={COMPANY_CONTACT.whatsappUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn-sm btn-whatsapp"
            title={`WhatsApp ${COMPANY_CONTACT.name}`}
            aria-label={`Chat on WhatsApp with ${COMPANY_CONTACT.name}`}
          >
            <MessageCircle size={13} />
            <span className="theme-label">WhatsApp</span>
          </a>
          <button
            type="button"
            className="btn btn-sm btn-ghost"
            title="Reset conversation"
            aria-label="Reset conversation"
            onClick={() => setMessages(INITIAL_CHAT_MESSAGES)}
          >
            <RotateCcw size={14} />
          </button>
          {compact && onExpandFullPage && (
            <button
              type="button"
              className="btn btn-sm btn-ghost"
              title="Open full Chatbot page"
              aria-label="Open full Chatbot page"
              onClick={onExpandFullPage}
            >
              <Maximize2 size={14} />
            </button>
          )}
          {onClose && (
            <button
              type="button"
              className="btn btn-sm btn-ghost"
              title="Minimize chat"
              aria-label="Minimize chat"
              onClick={onClose}
            >
              <X size={15} />
            </button>
          )}
        </div>
      </div>

      <div className="chatbot-messages">
        {messages.map((m, idx) => (
          <div key={idx} className={`chat-bubble-row ${m.role}`}>
            <div className={`chat-bubble ${m.role}`}>{m.text}</div>

            {m.role === 'bot' && (m.actions || []).length > 0 && (
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, maxWidth: '94%' }}>
                {m.actions.map((act) =>
                  act.href ? (
                    <a
                      key={`${act.label}-${act.href}`}
                      href={act.href}
                      target={act.href.startsWith('http') ? '_blank' : undefined}
                      rel={act.href.startsWith('http') ? 'noopener noreferrer' : undefined}
                      className={`btn btn-sm ${act.href.includes('wa.me') ? 'btn-whatsapp' : ''}`}
                      style={
                        act.href.includes('wa.me')
                          ? undefined
                          : act.href.startsWith('mailto:')
                            ? { borderColor: 'rgba(99,102,241,0.35)', color: 'var(--accent-hover)', textDecoration: 'none' }
                            : { borderColor: 'rgba(16,185,129,0.4)', color: 'var(--green)', textDecoration: 'none' }
                      }
                    >
                      {act.href.includes('wa.me') && <MessageCircle size={13} />}
                      {act.href.startsWith('mailto:') && <Mail size={13} />}
                      {act.label}
                    </a>
                  ) : (
                    <button
                      key={`${act.label}-${act.route}`}
                      type="button"
                      className="btn btn-sm"
                      style={{ borderColor: 'rgba(99,102,241,0.35)', color: 'var(--accent-hover)' }}
                      onClick={() => handleActionClick(act.route)}
                    >
                      {act.label} <ArrowRight size={12} />
                    </button>
                  )
                )}
              </div>
            )}

            {m.role === 'bot' && idx === messages.length - 1 && (m.suggestions || []).length > 0 && (
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginTop: 2, maxWidth: '94%' }}>
                {m.suggestions.map((sug) => (
                  <button
                    key={sug}
                    type="button"
                    className="nav-badge"
                    style={{
                      cursor: 'pointer',
                      border: '1px solid var(--border)',
                      padding: '4px 9px',
                      background: 'var(--bg-subtle)',
                    }}
                    onClick={() => sendMessage(sug)}
                  >
                    {sug}
                  </button>
                ))}
              </div>
            )}
          </div>
        ))}

        {sending && (
          <div className="chat-bubble-row bot">
            <div className="chat-bubble bot" style={{ color: 'var(--text-muted)' }}>
              Thinking...
            </div>
          </div>
        )}
        <div ref={bottomRef} />
      </div>

      <form
        className="chatbot-input-bar"
        onSubmit={(e) => {
          e.preventDefault();
          sendMessage();
        }}
      >
        <input
          className="input"
          placeholder="Ask about services, pricing, Dnyansons Team, or tools..."
          value={input}
          onChange={(e) => setInput(e.target.value)}
          disabled={sending}
        />
        <button type="submit" className="btn btn-primary" disabled={sending || !input.trim()}>
          <Send size={14} />
        </button>
      </form>
    </div>
  );
}
