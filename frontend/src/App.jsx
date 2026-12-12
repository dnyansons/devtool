import React, { Suspense, lazy, useCallback, useEffect, useState } from 'react';
import { api } from './api/client';
import { parsePathToRoute, routeToPath, applyDocumentSEO } from './utils/seoRouter';
import { trackPageView } from './utils/analytics';
import Layout from './components/Layout';
import CommandPalette from './components/CommandPalette';
import { INITIAL_CHAT_MESSAGES } from './components/ChatbotPanel';
import { PageLoader, TopProgressBar } from './components/Loader';
import HomePage from './pages/HomePage';

const AboutPage = lazy(() => import('./pages/AboutPage'));
const ServicesPage = lazy(() => import('./pages/ServicesPage'));
const CaseStudiesPage = lazy(() => import('./pages/CaseStudiesPage'));
const LegalPage = lazy(() => import('./pages/LegalPage'));
const ContactPage = lazy(() => import('./pages/ContactPage'));
const ChatbotPage = lazy(() => import('./pages/ChatbotPage'));
const ToolsHubPage = lazy(() => import('./pages/ToolsHubPage'));
const StudyHubPage = lazy(() => import('./pages/StudyHubPage'));
const InterviewHub = lazy(() => import('./pages/InterviewHub'));
const QuestionDetail = lazy(() => import('./pages/QuestionDetail'));
const AiToolsHub = lazy(() => import('./pages/AiToolsHub'));
const ComparisonsHub = lazy(() => import('./pages/ComparisonsHub'));
const SitemapPage = lazy(() => import('./pages/SitemapPage'));
const AdminDashboard = lazy(() => import('./pages/AdminDashboard'));

const JsonTool = lazy(() => import('./tools/JsonTool'));
const Base64Tool = lazy(() => import('./tools/Base64Tool'));
const JwtTool = lazy(() => import('./tools/JwtTool'));
const SqlTool = lazy(() => import('./tools/SqlTool'));
const UrlTool = lazy(() => import('./tools/UrlTool'));
const CronTool = lazy(() => import('./tools/CronTool'));
const RegexTool = lazy(() => import('./tools/RegexTool'));
const DiffTool = lazy(() => import('./tools/DiffTool'));
const JsonToCodeTool = lazy(() => import('./tools/JsonToCodeTool'));
const HashTool = lazy(() => import('./tools/HashTool'));
const UuidPasswordTool = lazy(() => import('./tools/UuidPasswordTool'));
const ExplainCodeTool = lazy(() => import('./tools/ExplainCodeTool'));
const SqlGeneratorTool = lazy(() => import('./tools/SqlGeneratorTool'));

const TOOL_COMPONENTS = {
  json: JsonTool,
  base64: Base64Tool,
  jwt: JwtTool,
  sql: SqlTool,
  url: UrlTool,
  cron: CronTool,
  regex: RegexTool,
  diff: DiffTool,
  'json-to-code': JsonToCodeTool,
  hash: HashTool,
  'uuid-password': UuidPasswordTool,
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
  const [bootLoading, setBootLoading] = useState(true);
  const [navLoading, setNavLoading] = useState(false);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('Dnyansons_theme_v2', theme);
  }, [theme]);

  const refreshStats = useCallback(() => {
    api.stats().then(setStats).catch(() => {});
  }, []);

  useEffect(() => {
    let active = true;
    Promise.allSettled([
      api.health().then((r) => active && setHealth(r)).catch(() => active && setHealth({ mysql: false })),
      api.stats().then((r) => active && setStats(r)),
      api.listQuestions().then((r) => active && setAllQuestions(r.questions || [])),
      api.listComparisons().then((r) => active && setAllComparisons(r.comparisons || [])),
      api.listStudyGuides().then((r) => active && setAllStudyGuides(r.guides || [])),
    ]).finally(() => {
      if (active) setBootLoading(false);
    });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!navLoading) return undefined;
    const t = setTimeout(() => setNavLoading(false), 320);
    return () => clearTimeout(t);
  }, [navLoading]);

  const navigate = useCallback(
    (nextRoute) => {
      setNavLoading(true);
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
      setNavLoading(true);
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
    trackPageView(canonicalPath || window.location.pathname, document.title);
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
    if (route.page === 'case-studies') {
      return <CaseStudiesPage initialDomain={route.domain || 'all'} onNavigate={navigate} />;
    }
    if (route.page === 'privacy-policy') {
      return <LegalPage mode="privacy" onNavigate={navigate} />;
    }
    if (route.page === 'terms') {
      return <LegalPage mode="terms" onNavigate={navigate} />;
    }
    if (route.page === 'contact') {
      return (
        <ContactPage
          preselectedService={route.service}
          prefillTechStack={route.tech_stack}
          prefillBudget={route.budget}
          prefillMessage={route.message}
          onNavigate={navigate}
        />
      );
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
    if (route.page === 'admin') {
      return <AdminDashboard onNavigate={navigate} />;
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
    <>
      <TopProgressBar active={bootLoading || navLoading} />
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
        <Suspense
          fallback={
            <div className="company-container">
              <PageLoader
                label="Loading page"
                sublabel="Preparing Dnyansons module..."
                variant="detail"
              />
            </div>
          }
        >
          {renderPage()}
        </Suspense>
        <CommandPalette
          open={paletteOpen}
          onClose={() => setPaletteOpen(false)}
          onNavigate={navigate}
          questions={allQuestions}
          comparisons={allComparisons}
          studyGuides={allStudyGuides}
        />
      </Layout>
    </>
  );
}
