import React, { useCallback, useEffect, useState } from 'react';
import { api } from './api/client';
import { parsePathToRoute, routeToPath, applyDocumentSEO } from './utils/seoRouter';
import Layout from './components/Layout';
import CommandPalette from './components/CommandPalette';
import { INITIAL_CHAT_MESSAGES } from './components/ChatbotPanel';
import HomePage from './pages/HomePage';
import AboutPage from './pages/AboutPage';
import ServicesPage from './pages/ServicesPage';
import ContactPage from './pages/ContactPage';
import ChatbotPage from './pages/ChatbotPage';
import ToolsHubPage from './pages/ToolsHubPage';
import StudyHubPage from './pages/StudyHubPage';
import InterviewHub from './pages/InterviewHub';
import QuestionDetail from './pages/QuestionDetail';
import AiToolsHub from './pages/AiToolsHub';
import ComparisonsHub from './pages/ComparisonsHub';
import SitemapPage from './pages/SitemapPage';
import JsonTool from './tools/JsonTool';
import Base64Tool from './tools/Base64Tool';
import JwtTool from './tools/JwtTool';
import SqlTool from './tools/SqlTool';
import UrlTool from './tools/UrlTool';
import CronTool from './tools/CronTool';
import RegexTool from './tools/RegexTool';
import ExplainCodeTool from './tools/ExplainCodeTool';
import SqlGeneratorTool from './tools/SqlGeneratorTool';

const TOOL_COMPONENTS = {
  json: JsonTool,
  base64: Base64Tool,
  jwt: JwtTool,
  sql: SqlTool,
  url: UrlTool,
  cron: CronTool,
  regex: RegexTool,
};

const AI_TOOL_COMPONENTS = {
  'explain-code': ExplainCodeTool,
  'sql-generator': SqlGeneratorTool,
};

export default function App() {
  const [route, setRoute] = useState(() => parsePathToRoute(window.location.pathname));
  const [theme, setTheme] = useState(() => localStorage.getItem('Dnyansons_theme_v2') || 'light');
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [chatOpen, setChatOpen] = useState(false);
  const [chatMessages, setChatMessages] = useState(INITIAL_CHAT_MESSAGES);
  const [health, setHealth] = useState(null);
  const [stats, setStats] = useState(null);
  const [allQuestions, setAllQuestions] = useState([]);
  const [allComparisons, setAllComparisons] = useState([]);
  const [allStudyGuides, setAllStudyGuides] = useState([]);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('Dnyansons_theme_v2', theme);
  }, [theme]);

  const refreshStats = useCallback(() => {
    api.stats().then(setStats).catch(() => {});
  }, []);

  useEffect(() => {
    api.health().then(setHealth).catch(() => setHealth({ mysql: false }));
    refreshStats();
    api.listQuestions().then((r) => setAllQuestions(r.questions || [])).catch(() => {});
    api.listComparisons().then((r) => setAllComparisons(r.comparisons || [])).catch(() => {});
    api.listStudyGuides().then((r) => setAllStudyGuides(r.guides || [])).catch(() => {});
  }, [refreshStats]);

  const navigate = useCallback(
    (nextRoute) => {
      setRoute(nextRoute);
      const nextPath = routeToPath(nextRoute, allQuestions);
      if (window.location.pathname !== nextPath) {
        window.history.pushState(nextRoute, '', nextPath);
      }
      window.scrollTo({ top: 0, behavior: 'smooth' });
    },
    [allQuestions]
  );

  useEffect(() => {
    const onPopState = () => {
      setRoute(parsePathToRoute(window.location.pathname));
    };
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, []);

  useEffect(() => {
    applyDocumentSEO(route, allQuestions, allComparisons, allStudyGuides);
    // Normalize legacy/short URLs (e.g. /tools/json -> /tools/json-formatter-validator)
    const canonicalPath = routeToPath(route, allQuestions);
    if (canonicalPath && window.location.pathname !== canonicalPath && allQuestions.length > 0) {
      window.history.replaceState(route, '', canonicalPath);
    }
  }, [route, allQuestions, allComparisons, allStudyGuides]);

  useEffect(() => {
    const onKey = (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setPaletteOpen((v) => !v);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const renderPage = () => {
    if (route.page === 'about') {
      return <AboutPage onNavigate={navigate} stats={stats} />;
    }
    if (route.page === 'services') {
      return <ServicesPage onNavigate={navigate} />;
    }
    if (route.page === 'contact') {
      return <ContactPage preselectedService={route.service} onNavigate={navigate} />;
    }
    if (route.page === 'chatbot') {
      return (
        <ChatbotPage
          messages={chatMessages}
          setMessages={setChatMessages}
          onNavigate={navigate}
        />
      );
    }
    if (route.page === 'tools-hub') {
      return <ToolsHubPage onNavigate={navigate} stats={stats} />;
    }
    if (route.page === 'tool') {
      const ToolComp = TOOL_COMPONENTS[route.id] || JsonTool;
      return <ToolComp />;
    }
    if (route.page === 'study') {
      return <StudyHubPage onNavigate={navigate} />;
    }
    if (route.page === 'study-detail') {
      return <StudyHubPage slug={route.slug} onNavigate={navigate} />;
    }
    if (route.page === 'ai-hub') {
      return <AiToolsHub onNavigate={navigate} />;
    }
    if (route.page === 'ai-tool') {
      const AiComp = AI_TOOL_COMPONENTS[route.id] || ExplainCodeTool;
      return <AiComp />;
    }
    if (route.page === 'comparisons') {
      return <ComparisonsHub onNavigate={navigate} />;
    }
    if (route.page === 'comparison') {
      return <ComparisonsHub slug={route.slug} onNavigate={navigate} />;
    }
    if (route.page === 'interview') {
      return <InterviewHub category={route.category} onNavigate={navigate} onStatsChange={refreshStats} />;
    }
    if (route.page === 'question') {
      return <QuestionDetail slug={route.slug} onNavigate={navigate} onStatsChange={refreshStats} />;
    }
    if (route.page === 'sitemap') {
      return (
        <SitemapPage
          onNavigate={navigate}
          questions={allQuestions}
          comparisons={allComparisons}
          studyGuides={allStudyGuides}
        />
      );
    }
    return (
      <HomePage
        onNavigate={navigate}
        stats={stats}
        onOpenChat={() => setChatOpen(true)}
      />
    );
  };

  return (
    <Layout
      route={route}
      onNavigate={navigate}
      theme={theme}
      onToggleTheme={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
      onOpenPalette={() => setPaletteOpen(true)}
      health={health}
      stats={stats}
      chatOpen={chatOpen}
      onToggleChat={setChatOpen}
      chatMessages={chatMessages}
      setChatMessages={setChatMessages}
    >
      {renderPage()}
      <CommandPalette
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        onNavigate={navigate}
        questions={allQuestions}
        comparisons={allComparisons}
        studyGuides={allStudyGuides}
      />
    </Layout>
  );
}
