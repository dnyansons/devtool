import React from 'react';
import { MessageSquare, MessageCircle } from 'lucide-react';
import ChatbotPanel from './ChatbotPanel';
import { COMPANY_CONTACT } from '../data/catalog';

export default function ChatbotWidget({
  open,
  onToggle,
  messages,
  setMessages,
  onNavigate,
}) {
  if (!open) {
    return (
      <div className="floating-chat-stack">
        <a
          href={COMPANY_CONTACT.whatsappUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="whatsapp-fab"
          title={`WhatsApp ${COMPANY_CONTACT.name} (${COMPANY_CONTACT.phoneDisplay})`}
          aria-label={`Chat on WhatsApp with ${COMPANY_CONTACT.name}`}
        >
          <MessageCircle size={18} />
          <span className="chatbot-fab-label">WhatsApp Chat</span>
        </a>

        <button
          type="button"
          className="chatbot-fab"
          aria-label="Open Dnyansons Assistant Chatbot"
          onClick={() => onToggle(true)}
        >
          <MessageSquare size={18} />
          <span className="chatbot-fab-label">Assistant Bot</span>
        </button>
      </div>
    );
  }

  return (
    <div className="chatbot-drawer" role="dialog" aria-label="Dnyansons Assistant Chatbot">
      <ChatbotPanel
        compact
        messages={messages}
        setMessages={setMessages}
        onNavigate={onNavigate}
        onClose={() => onToggle(false)}
        onExpandFullPage={() => {
          onToggle(false);
          onNavigate({ page: 'chatbot' });
        }}
      />
    </div>
  );
}
