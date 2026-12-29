import React, { Component, Suspense, lazy, useCallback, useEffect, useRef, useState } from 'react';
import { api } from './api/client';
import { parsePathToRoute, routeToPath, applyDocumentSEO } from './utils/seoRouter';
import { trackPageView } from './utils/analytics';
import Layout from './components/Layout';
import CommandPalette from './components/CommandPalette';
import { INITIAL_CHAT_MESSAGES } from './components/ChatbotPanel';
import { PageLoader, TopProgressBar } from './components/Loader';
import ToolGuideSection from './components/ToolGuideSection';
import HomePage from './pages/HomePage';

function lazyWithRetry(importer, chunkKey) {
  return lazy(() =>
    importer().catch((err) => {
      try {
        const storageKey = `dnyansons_chunk_retry_${chunkKey}`;
        if (!window.sessionStorage.getItem(storageKey)) {
          window.sessionStorage.setItem(storageKey, '1');
          window.location.reload();
          return new Promise(() => {});
        }
        window.sessionStorage.removeItem(storageKey);
      } catch {
        // Ignore storage errors
      }
      throw err;
    })
  );
}

class RouteErrorBoundary extends Component {
  constructor(props) {
    super(props);
    this.state = { hasError: false };
  }

  static getDerivedStateFromError() {
    return { hasError: true };
  }

  componentDidUpdate(prevProps) {
    if (this.state.hasError && prevProps.routeKey !== this.props.routeKey) {
      this.setState({ hasError: false });
    }
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="company-container" style={{ paddingTop: 42, paddingBottom: 42 }}>
          <div className="card-flat" style={{ maxWidth: 520, margin: '0 auto', textAlign: 'center', padding: 28 }}>
            <h2 style={{ margin: '0 0 8px 0', fontSize: 18, fontWeight: 800 }}>Page Update Available</h2>
            <p style={{ margin: '0 0 16px 0', fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.55 }}>
              A newer version of this page was deployed or a module failed to load. Refresh once to load the latest bundle.
            </p>
            <div style={{ display: 'flex', justifyContent: 'center', gap: 10, flexWrap: 'wrap' }}>
              <button type="button" className="btn btn-primary" onClick={() => window.location.reload()}>
                Reload Page
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => {
                  this.setState({ hasError: false });
                  this.props.onGoHome?.();
                }}
              >
                Back to Home
              </button>
            </div>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}

const AboutPage = lazyWithRetry(() => import('./pages/AboutPage'), 'about');
const ServicesPage = lazyWithRetry(() => import('./pages/ServicesPage'), 'services');
const CaseStudiesPage = lazyWithRetry(() => import('./pages/CaseStudiesPage'), 'case-studies');
const ReadinessAuditPage = lazyWithRetry(() => import('./pages/ReadinessAuditPage'), 'audit');
const LegalPage = lazyWithRetry(() => import('./pages/LegalPage'), 'legal');
const ContactPage = lazyWithRetry(() => import('./pages/ContactPage'), 'contact');
const ChatbotPage = lazyWithRetry(() => import('./pages/ChatbotPage'), 'chatbot');
const ToolsHubPage = lazyWithRetry(() => import('./pages/ToolsHubPage'), 'tools-hub');
const StudyHubPage = lazyWithRetry(() => import('./pages/StudyHubPage'), 'study');
const InterviewHub = lazyWithRetry(() => import('./pages/InterviewHub'), 'interview');
const QuestionDetail = lazyWithRetry(() => import('./pages/QuestionDetail'), 'question');
const AiToolsHub = lazyWithRetry(() => import('./pages/AiToolsHub'), 'ai-hub');
const ComparisonsHub = lazyWithRetry(() => import('./pages/ComparisonsHub'), 'comparisons');
const SitemapPage = lazyWithRetry(() => import('./pages/SitemapPage'), 'sitemap');
const AdminDashboard = lazyWithRetry(() => import('./pages/AdminDashboard'), 'admin');

const JsonTool = lazyWithRetry(() => import('./tools/JsonTool'), 'tool-json');
const Base64Tool = lazyWithRetry(() => import('./tools/Base64Tool'), 'tool-base64');
const JwtTool = lazyWithRetry(() => import('./tools/JwtTool'), 'tool-jwt');
const SqlTool = lazyWithRetry(() => import('./tools/SqlTool'), 'tool-sql');
const UrlTool = lazyWithRetry(() => import('./tools/UrlTool'), 'tool-url');
const CronTool = lazyWithRetry(() => import('./tools/CronTool'), 'tool-cron');
const RegexTool = lazyWithRetry(() => import('./tools/RegexTool'), 'tool-regex');
const DiffTool = lazyWithRetry(() => import('./tools/DiffTool'), 'tool-diff');
const JsonToCodeTool = lazyWithRetry(() => import('./tools/JsonToCodeTool'), 'tool-json-to-code');
const HashTool = lazyWithRetry(() => import('./tools/HashTool'), 'tool-hash');
const UuidPasswordTool = lazyWithRetry(() => import('./tools/UuidPasswordTool'), 'tool-uuid-password');
const ExplainCodeTool = lazyWithRetry(() => import('./tools/ExplainCodeTool'), 'ai-explain');
const SqlGeneratorTool = lazyWithRetry(() => import('./tools/SqlGeneratorTool'), 'ai-sql');
const SqlOptimizerTool = lazyWithRetry(() => import('./tools/SqlOptimizerTool'), 'ai-sql-optimizer');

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
  'sql-optimizer': SqlOptimizerTool,
};

const CATALOG_ROUTES = new Set([
  'sitemap',
  'interview',
  'question',
  'comparisons',
  'comparison',
  'study',
  'study-detail',
]);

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
  const [navLoading, setNavLoading] = useState(false);
  const catalogStateRef = useRef('idle');

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('Dnyansons_theme_v2', theme);
  }, [theme]);

  const refreshStats = useCallback(() => {
    api.stats({ timeoutMs: 3000 }).then(setStats).catch(() => {});
  }, []);

  const ensureCatalogLoaded = useCallback(() => {
    if (catalogStateRef.current !== 'idle') return;
    catalogStateRef.current = 'loading';
    Promise.allSettled([
      api.listQuestions({}, { timeoutMs: 4500 }).then((r) => setAllQuestions(r.questions || [])),
      api.listComparisons({}, { timeoutMs: 4500 }).then((r) => setAllComparisons(r.comparisons || [])),
      api.listStudyGuides({}, { timeoutMs: 4500 }).then((r) => setAllStudyGuides(r.guides || [])),
    ]).then(() => {
      catalogStateRef.current = 'done';
    });
  }, []);

  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      Promise.allSettled([
        api.health({ timeoutMs: 2500 }).then((r) => active && setHealth(r)).catch(() => active && setHealth({ mysql: false })),
        api.stats({ timeoutMs: 2500 }).then((r) => active && setStats(r)),
      ]);
    }, 120);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, []);

  useEffect(() => {
    if (paletteOpen || CATALOG_ROUTES.has(route.page)) {
      ensureCatalogLoaded();
    }
  }, [paletteOpen, route.page, ensureCatalogLoaded]);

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
    if (route.page === 'audit') {
      return <ReadinessAuditPage onNavigate={navigate} />;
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
      const resolvedId = TOOL_COMPONENTS[route.id] ? route.id : 'json';
      const ToolComp = TOOL_COMPONENTS[resolvedId];
      return (
        <>
          <ToolComp />
          <ToolGuideSection toolId={resolvedId} onNavigate={navigate} />
        </>
      );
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
      const resolvedAiId = AI_TOOL_COMPONENTS[route.id] ? route.id : 'explain-code';
      const AiComp = AI_TOOL_COMPONENTS[resolvedAiId];
      return (
        <>
          <AiComp />
          <ToolGuideSection toolId={resolvedAiId} onNavigate={navigate} />
        </>
      );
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
      <TopProgressBar active={navLoading} />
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
        <RouteErrorBoundary
          routeKey={routeToPath(route, allQuestions)}
          onGoHome={() => navigate({ page: 'home' })}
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
        </RouteErrorBoundary>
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
