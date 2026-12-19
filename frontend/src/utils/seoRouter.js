import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS } from '../data/catalog';

const DEFAULT_TITLE = 'Dnyansons — Custom Web & Application Software Development + Free Dev Tools';
const DEFAULT_DESC =
  'Custom web application development (React, Go, PHP, Node.js), application software, and MySQL architecture—backed by free developer tools, study guides, and interview prep.';

export const COMPANY_PAGES = ['home', 'about', 'services', 'case-studies', 'audit', 'contact', 'chatbot', 'privacy-policy', 'terms', 'admin'];

export function isCompanyPage(page) {
  return COMPANY_PAGES.includes(page);
}

export function findToolByIdOrSlug(val) {
  return DEVELOPER_TOOLS.find((t) => t.id === val || t.slug === val);
}

export function findCategoryByIdOrSlug(val) {
  return INTERVIEW_CATEGORIES.find((c) => c.id === val || c.slug === val);
}

export function findAiToolByIdOrSlug(val) {
  return AI_TOOLS.find((t) => t.id === val || t.slug === val);
}

export function parsePathToRoute(pathname) {
  const clean = (pathname || '/').replace(/\/+$/, '') || '/';
  const parts = clean.split('/').filter(Boolean);

  if (parts.length === 0) {
    return { page: 'home' };
  }

  if (parts.length === 1) {
    if (parts[0] === 'about') return { page: 'about' };
    if (parts[0] === 'services') return { page: 'services' };
    if (parts[0] === 'case-studies') return { page: 'case-studies' };
    if (parts[0] === 'audit') return { page: 'audit' };
    if (parts[0] === 'privacy-policy') return { page: 'privacy-policy' };
    if (parts[0] === 'terms') return { page: 'terms' };
    if (parts[0] === 'contact') return { page: 'contact' };
    if (parts[0] === 'chatbot' || parts[0] === 'chat') return { page: 'chatbot' };
    if (parts[0] === 'sitemap') return { page: 'sitemap' };
    if (parts[0] === 'admin') return { page: 'admin' };
  }

  if (parts[0] === 'tools') {
    if (parts[1]) {
      const tool = findToolByIdOrSlug(parts[1]);
      if (tool) return { page: 'tool', id: tool.id };
    }
    return { page: 'tools-hub' };
  }

  if (parts[0] === 'study') {
    if (parts[1]) {
      return { page: 'study-detail', slug: parts[1] };
    }
    return { page: 'study' };
  }

  if (parts[0] === 'ai-tools') {
    if (parts[1]) {
      const aiTool = findAiToolByIdOrSlug(parts[1]);
      if (aiTool) return { page: 'ai-tool', id: aiTool.id };
    }
    return { page: 'ai-hub' };
  }

  if (parts[0] === 'comparisons') {
    if (parts[1]) {
      return { page: 'comparison', slug: parts[1] };
    }
    return { page: 'comparisons' };
  }

  if (parts[0] === 'interview') {
    if (parts[1]) {
      const cat = findCategoryByIdOrSlug(parts[1]);
      if (parts[2]) {
        return { page: 'question', slug: parts[2], category: cat?.id };
      }
      if (cat) {
        return { page: 'interview', category: cat.id };
      }
    }
    return { page: 'interview', category: INTERVIEW_CATEGORIES[0].id };
  }

  if (parts[0] === 'questions' && parts[1]) {
    return { page: 'question', slug: parts[1] };
  }

  return { page: 'home' };
}

export function routeToPath(route, questions = []) {
  if (!route || route.page === 'home') return '/';
  if (route.page === 'about') return '/about';
  if (route.page === 'services') return '/services';
  if (route.page === 'case-studies') return '/case-studies';
  if (route.page === 'audit') return '/audit';
  if (route.page === 'privacy-policy') return '/privacy-policy';
  if (route.page === 'terms') return '/terms';
  if (route.page === 'contact') return '/contact';
  if (route.page === 'chatbot') return '/chatbot';
  if (route.page === 'sitemap') return '/sitemap';
  if (route.page === 'admin') return '/admin';
  if (route.page === 'tools-hub') return '/tools';

  if (route.page === 'tool') {
    const tool = findToolByIdOrSlug(route.id);
    return `/tools/${tool ? tool.slug : route.id}`;
  }

  if (route.page === 'study') return '/study';
  if (route.page === 'study-detail') return `/study/${route.slug}`;

  if (route.page === 'ai-hub') {
    return '/ai-tools';
  }

  if (route.page === 'ai-tool') {
    const t = findAiToolByIdOrSlug(route.id);
    return `/ai-tools/${t ? t.slug : route.id}`;
  }

  if (route.page === 'comparisons') {
    return '/comparisons';
  }

  if (route.page === 'comparison') {
    return `/comparisons/${route.slug}`;
  }

  if (route.page === 'interview') {
    const cat = findCategoryByIdOrSlug(route.category);
    return `/interview/${cat ? cat.slug : route.category}`;
  }

  if (route.page === 'question') {
    const q = questions.find((item) => item.slug === route.slug);
    const catId = route.category || q?.category;
    const cat = findCategoryByIdOrSlug(catId);
    if (cat) {
      return `/interview/${cat.slug}/${route.slug}`;
    }
    return `/questions/${route.slug}`;
  }

  return '/';
}

export function applyDocumentSEO(route, questions = [], comparisons = [], studyGuides = []) {
  let title = DEFAULT_TITLE;
  let description = DEFAULT_DESC;

  if (route.page === 'about') {
    title = 'About Us — Engineering Team, Stack & Philosophy | Dnyansons';
    description =
      'Learn about Dnyansons Software & Web Engineering—our React, Go, PHP, Node.js, and MySQL stack, delivery standards, and open developer ecosystem.';
  } else if (route.page === 'services') {
    title = 'Web & Application Software Development Services | Dnyansons';
    description =
      'Custom web apps, business application software, Go/Node.js/PHP backend APIs, and MySQL performance architecture delivered iteratively.';
  } else if (route.page === 'case-studies') {
    title = 'Case Studies & Project Scope Estimator (E-Commerce, Multimedia, Healthcare) | Dnyansons';
    description =
      'Explore 15+ years of production architecture case studies across E-Commerce, Multimedia/OTT, Healthcare, FinTech, Logistics, and EdTech, plus an interactive project scope estimator.';
  } else if (route.page === 'audit') {
    title = 'Free Web App, Security & MySQL Readiness Audit | Dnyansons';
    description =
      'Score your web application across Security, MySQL scalability, Reliability, and SEO in 60 seconds and get an actionable engineering hardening plan.';
  } else if (route.page === 'privacy-policy') {
    title = 'Privacy Policy & AdSense / Data Handling | Dnyansons';
    description =
      'Read Dnyansons Privacy Policy covering browser-first developer tool processing, Google AdSense cookies, analytics, and project inquiry confidentiality.';
  } else if (route.page === 'terms') {
    title = 'Terms of Service & Engineering Guidelines | Dnyansons';
    description =
      'Terms of use for Dnyansons free developer tools, coding sandbox, study guides, and custom software engineering services.';
  } else if (route.page === 'contact') {
    title = 'Contact Us & Start a Software Project | Dnyansons';
    description =
      'Send your custom web application, backend API, or software project requirements to Dnyansons for an architecture plan and estimate.';
  } else if (route.page === 'chatbot') {
    title = 'Dnyansons Assistant — Project Scoping & Tech Stack Chatbot | Dnyansons';
    description =
      'Chat with the Dnyansons Assistant for software service details, stack recommendations, project timelines, and quick navigation to tools and study guides.';
  } else if (route.page === 'tools-hub') {
    title = 'Free Developer Tools Hub — JSON, Diff, Hash, UUID, SQL, JWT, Regex & More | Dnyansons';
    description =
      'Zero-clutter online developer utilities for JSON, Base64, JWT, SQL, URL, Cron, Regex, Diffing, Codegen, Hashing, and UUID/Password generation.';
  } else if (route.page === 'tool') {
    const tool = findToolByIdOrSlug(route.id);
    if (tool) {
      title = tool.seoTitle;
      description = tool.seoDescription;
    }
  } else if (route.page === 'study') {
    title = 'Developer Study Material & Engineering Cheatsheets | Dnyansons';
    description =
      'Structured study guides and cheatsheets for Go, React JS, MySQL/SQL, PHP 8, Node.js, and web application security.';
  } else if (route.page === 'study-detail') {
    const guide = studyGuides.find((g) => g.slug === route.slug);
    if (guide) {
      title = `${guide.title} | Dnyansons`;
      description = guide.summary || DEFAULT_DESC;
    }
  } else if (route.page === 'sitemap') {
    title = 'Sitemap & URL Directory | Dnyansons';
    description =
      'Browse all services, free developer tools, study guides, tech comparisons, and interview questions on Dnyansons.';
  } else if (route.page === 'admin') {
    title = 'Admin Console | Dnyansons';
    description = 'Protected Dnyansons operations console.';
  } else if (route.page === 'ai-hub') {
    title = 'AI Developer Tools — Code Explainer, SQL Generator & SQL Optimizer | Dnyansons';
    description = 'AI-assisted developer tools for instant code explanations, schema-aware SQL generation, and MySQL query & index optimization.';
  } else if (route.page === 'ai-tool') {
    const t = findAiToolByIdOrSlug(route.id);
    if (t) {
      title = t.seoTitle;
      description = t.seoDescription;
    }
  } else if (route.page === 'comparisons') {
    title = 'Developer Tech Comparisons — Go vs PHP, MySQL vs Postgres, REST vs GraphQL | Dnyansons';
    description = 'Side-by-side engineering comparisons across languages, databases, APIs, security, and concurrency patterns.';
  } else if (route.page === 'comparison') {
    const cmp = comparisons.find((c) => c.slug === route.slug);
    if (cmp) {
      title = `${cmp.title} | Dnyansons`;
      description = cmp.summary || DEFAULT_DESC;
    }
  } else if (route.page === 'interview') {
    const cat = findCategoryByIdOrSlug(route.category);
    if (cat) {
      title = cat.seoTitle;
      description = cat.seoDescription;
    }
  } else if (route.page === 'question') {
    const q = questions.find((item) => item.slug === route.slug);
    if (q) {
      const cat = findCategoryByIdOrSlug(q.category);
      title = `${q.title} — ${cat ? cat.shortName : 'Interview'} | Dnyansons`;
      description = q.summary || DEFAULT_DESC;
    }
  }

  document.title = title;

  const setMeta = (attrName, attrVal, content) => {
    let tag = document.querySelector(`meta[${attrName}="${attrVal}"]`);
    if (!tag) {
      tag = document.createElement('meta');
      tag.setAttribute(attrName, attrVal);
      document.head.appendChild(tag);
    }
    tag.setAttribute('content', content);
  };

  setMeta('name', 'description', description);
  setMeta(
    'name',
    'robots',
    route.page === 'admin' ? 'noindex, nofollow' : 'index, follow'
  );
  setMeta('property', 'og:title', title);
  setMeta('property', 'og:description', description);
  setMeta('name', 'twitter:title', title);
  setMeta('name', 'twitter:description', description);

  const canonicalPath = routeToPath(route, questions);
  const canonicalUrl = `${window.location.origin}${canonicalPath}`;
  setMeta('property', 'og:url', canonicalUrl);

  let linkCanon = document.querySelector('link[rel="canonical"]');
  if (!linkCanon) {
    linkCanon = document.createElement('link');
    linkCanon.setAttribute('rel', 'canonical');
    document.head.appendChild(linkCanon);
  }
  linkCanon.setAttribute('href', canonicalUrl);
}
