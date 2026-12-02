import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS } from '../data/catalog';

const DEFAULT_TITLE = 'Dnyansons — Free Developer Tools & Programming Interview Platform';
const DEFAULT_DESC =
  'Free online developer tools for JSON formatting, Base64 encoding, JWT decoding, SQL formatting, URL encoding, Cron generation, and Regex testing—plus Go, PHP, and SQL interview prep.';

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

  if (parts[0] === 'tools' && parts[1]) {
    const tool = findToolByIdOrSlug(parts[1]);
    if (tool) return { page: 'tool', id: tool.id };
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

  if (parts[0] === 'interview' && parts[1]) {
    const cat = findCategoryByIdOrSlug(parts[1]);
    if (parts[2]) {
      return { page: 'question', slug: parts[2], category: cat?.id };
    }
    if (cat) {
      return { page: 'interview', category: cat.id };
    }
  }

  if (parts[0] === 'questions' && parts[1]) {
    return { page: 'question', slug: parts[1] };
  }

  return { page: 'home' };
}

export function routeToPath(route, questions = []) {
  if (!route || route.page === 'home') return '/';

  if (route.page === 'tool') {
    const tool = findToolByIdOrSlug(route.id);
    return `/tools/${tool ? tool.slug : route.id}`;
  }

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

export function applyDocumentSEO(route, questions = [], comparisons = []) {
  let title = DEFAULT_TITLE;
  let description = DEFAULT_DESC;

  if (route.page === 'tool') {
    const tool = findToolByIdOrSlug(route.id);
    if (tool) {
      title = tool.seoTitle;
      description = tool.seoDescription;
    }
  } else if (route.page === 'ai-hub') {
    title = 'AI Developer Tools — Code Explainer & SQL Generator | Dnyansons';
    description = 'AI-assisted developer tools for instant code explanations and schema-aware SQL generation.';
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

  let metaDesc = document.querySelector('meta[name="description"]');
  if (!metaDesc) {
    metaDesc = document.createElement('meta');
    metaDesc.setAttribute('name', 'description');
    document.head.appendChild(metaDesc);
  }
  metaDesc.setAttribute('content', description);

  const canonicalPath = routeToPath(route, questions);
  const canonicalUrl = `${window.location.origin}${canonicalPath}`;
  let linkCanon = document.querySelector('link[rel="canonical"]');
  if (!linkCanon) {
    linkCanon = document.createElement('link');
    linkCanon.setAttribute('rel', 'canonical');
    document.head.appendChild(linkCanon);
  }
  linkCanon.setAttribute('href', canonicalUrl);
}
