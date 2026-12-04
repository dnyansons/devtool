import React from 'react';

export function HeroSoftwareVector() {
  return (
    <svg
      viewBox="0 0 460 280"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className="vector-svg vector-hero"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="heroGradIndigo" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="var(--accent)" />
          <stop offset="100%" stopColor="var(--cyan)" />
        </linearGradient>
        <linearGradient id="heroGlowSoft" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="var(--accent)" stopOpacity="0.16" />
          <stop offset="100%" stopColor="var(--cyan)" stopOpacity="0.14" />
        </linearGradient>
      </defs>

      {/* Soft ambient backdrop blob */}
      <rect x="18" y="14" width="424" height="252" rx="22" fill="url(#heroGlowSoft)" />

      {/* Main Web Application Window */}
      <rect
        x="34"
        y="30"
        width="308"
        height="204"
        rx="14"
        fill="var(--surface)"
        stroke="var(--border-strong)"
        strokeWidth="1.5"
      />
      {/* Window header bar */}
      <path
        d="M34 44C34 36.268 40.268 30 48 30H328C335.732 30 342 36.268 342 44V58H34V44Z"
        fill="var(--surface-2)"
      />
      <line x1="34" y1="58" x2="342" y2="58" stroke="var(--border)" strokeWidth="1" />
      <circle cx="52" cy="44" r="4" fill="#fb7185" />
      <circle cx="66" cy="44" r="4" fill="#fbbf24" />
      <circle cx="80" cy="44" r="4" fill="#10b981" />
      <rect x="102" y="38" width="136" height="12" rx="6" fill="var(--surface-3)" />

      {/* App Sidebar inside mockup */}
      <rect x="46" y="70" width="62" height="150" rx="8" fill="var(--bg-subtle)" />
      <rect x="54" y="82" width="46" height="8" rx="4" fill="url(#heroGradIndigo)" />
      <rect x="54" y="98" width="38" height="6" rx="3" fill="var(--border-strong)" />
      <rect x="54" y="112" width="42" height="6" rx="3" fill="var(--border-strong)" />
      <rect x="54" y="126" width="34" height="6" rx="3" fill="var(--border-strong)" />
      <rect x="54" y="192" width="46" height="16" rx="6" fill="var(--green-soft)" />

      {/* Main Dashboard Chart + Cards */}
      <rect x="118" y="70" width="98" height="52" rx="8" fill="var(--surface-2)" stroke="var(--border)" />
      <rect x="128" y="80" width="44" height="6" rx="3" fill="var(--accent)" />
      <rect x="128" y="94" width="76" height="8" rx="4" fill="var(--text)" opacity="0.75" />
      <rect x="128" y="107" width="52" height="5" rx="2.5" fill="var(--green)" />

      <rect x="224" y="70" width="106" height="52" rx="8" fill="var(--surface-2)" stroke="var(--border)" />
      <rect x="234" y="80" width="48" height="6" rx="3" fill="var(--cyan)" />
      <path
        d="M236 108L254 98L272 103L292 88L316 94"
        stroke="url(#heroGradIndigo)"
        strokeWidth="2.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="316" cy="94" r="3.5" fill="var(--cyan)" />

      {/* API / Code Terminal block */}
      <rect x="118" y="132" width="212" height="88" rx="9" fill="#0f172a" />
      <rect x="130" y="144" width="64" height="6" rx="3" fill="#818cf8" />
      <rect x="202" y="144" width="46" height="6" rx="3" fill="#22d3ee" />
      <rect x="130" y="159" width="142" height="6" rx="3" fill="#cbd5e1" opacity="0.7" />
      <rect x="142" y="174" width="118" height="6" rx="3" fill="#34d399" opacity="0.85" />
      <rect x="130" y="189" width="90" height="6" rx="3" fill="#94a3b8" opacity="0.6" />
      <rect x="230" y="189" width="54" height="14" rx="7" fill="#10b981" fillOpacity="0.22" />

      {/* Mobile Companion Screen Overlapping Right */}
      <rect
        x="312"
        y="94"
        width="112"
        height="160"
        rx="16"
        fill="var(--surface)"
        stroke="var(--border-strong)"
        strokeWidth="1.5"
      />
      <rect x="352" y="103" width="32" height="4" rx="2" fill="var(--border-strong)" />
      <rect x="324" y="116" width="88" height="42" rx="8" fill="url(#heroGradIndigo)" />
      <rect x="333" y="127" width="52" height="6" rx="3" fill="#ffffff" />
      <rect x="333" y="139" width="36" height="5" rx="2.5" fill="#ffffff" opacity="0.75" />
      <rect x="324" y="166" width="88" height="24" rx="7" fill="var(--surface-2)" stroke="var(--border)" />
      <circle cx="337" cy="178" r="5" fill="var(--green)" />
      <rect x="348" y="175" width="52" height="6" rx="3" fill="var(--text-muted)" />
      <rect x="324" y="198" width="88" height="24" rx="7" fill="var(--surface-2)" stroke="var(--border)" />
      <circle cx="337" cy="210" r="5" fill="var(--cyan)" />
      <rect x="348" y="207" width="44" height="6" rx="3" fill="var(--text-muted)" />
      <rect x="340" y="232" width="56" height="12" rx="6" fill="var(--accent-soft)" />

      {/* Floating Verified Badge */}
      <rect
        x="236"
        y="16"
        width="156"
        height="34"
        rx="17"
        fill="var(--surface)"
        stroke="var(--border-strong)"
        strokeWidth="1.2"
      />
      <circle cx="255" cy="33" r="9" fill="var(--green-soft)" />
      <path
        d="M251 33L254 36L260 30"
        stroke="var(--green)"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <rect x="271" y="29" width="104" height="8" rx="4" fill="var(--text)" opacity="0.8" />
    </svg>
  );
}

export function ServiceVector({ id }) {
  if (id === 'web-apps') {
    return (
      <svg viewBox="0 0 120 76" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-mini" aria-hidden="true">
        <rect x="6" y="8" width="82" height="58" rx="8" fill="var(--bg-subtle)" stroke="var(--border-strong)" strokeWidth="1.3" />
        <line x1="6" y1="20" x2="88" y2="20" stroke="var(--border)" />
        <circle cx="15" cy="14" r="2.2" fill="#fb7185" />
        <circle cx="22" cy="14" r="2.2" fill="#fbbf24" />
        <circle cx="29" cy="14" r="2.2" fill="#10b981" />
        <rect x="14" y="27" width="42" height="7" rx="3.5" fill="var(--accent)" />
        <rect x="14" y="39" width="64" height="5" rx="2.5" fill="var(--border-strong)" />
        <rect x="14" y="49" width="48" height="5" rx="2.5" fill="var(--border-strong)" />
        <rect x="76" y="24" width="38" height="46" rx="7" fill="var(--surface)" stroke="var(--accent)" strokeWidth="1.3" />
        <rect x="83" y="33" width="24" height="12" rx="3" fill="var(--accent-soft)" />
        <rect x="83" y="50" width="24" height="4" rx="2" fill="var(--cyan)" />
        <rect x="83" y="58" width="18" height="4" rx="2" fill="var(--border-strong)" />
      </svg>
    );
  }

  if (id === 'application-software') {
    return (
      <svg viewBox="0 0 120 76" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-mini" aria-hidden="true">
        <rect x="8" y="10" width="104" height="56" rx="9" fill="var(--bg-subtle)" stroke="var(--border-strong)" strokeWidth="1.3" />
        <rect x="16" y="18" width="26" height="40" rx="5" fill="var(--surface)" stroke="var(--border)" />
        <rect x="21" y="25" width="16" height="4" rx="2" fill="var(--cyan)" />
        <rect x="21" y="34" width="14" height="4" rx="2" fill="var(--border-strong)" />
        <rect x="21" y="42" width="16" height="4" rx="2" fill="var(--border-strong)" />
        <rect x="48" y="18" width="56" height="18" rx="5" fill="var(--surface)" stroke="var(--border)" />
        <rect x="55" y="25" width="24" height="4" rx="2" fill="var(--accent)" />
        <circle cx="93" cy="27" r="4" fill="var(--green)" />
        <rect x="48" y="41" width="26" height="17" rx="5" fill="var(--cyan-soft)" />
        <rect x="78" y="41" width="26" height="17" rx="5" fill="var(--accent-soft)" />
      </svg>
    );
  }

  if (id === 'backend-apis') {
    return (
      <svg viewBox="0 0 120 76" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-mini" aria-hidden="true">
        <path d="M36 26L60 38L84 26M60 38V60" stroke="var(--green)" strokeWidth="1.8" strokeLinecap="round" />
        <rect x="10" y="10" width="38" height="22" rx="6" fill="var(--surface)" stroke="var(--border-strong)" strokeWidth="1.3" />
        <circle cx="20" cy="21" r="3" fill="var(--accent)" />
        <rect x="27" y="19" width="14" height="4" rx="2" fill="var(--text-muted)" />
        <rect x="72" y="10" width="38" height="22" rx="6" fill="var(--surface)" stroke="var(--border-strong)" strokeWidth="1.3" />
        <circle cx="82" cy="21" r="3" fill="var(--cyan)" />
        <rect x="89" y="19" width="14" height="4" rx="2" fill="var(--text-muted)" />
        <rect x="38" y="46" width="44" height="22" rx="6" fill="var(--green-soft)" stroke="var(--green)" strokeWidth="1.3" />
        <rect x="48" y="55" width="24" height="4" rx="2" fill="var(--green)" />
      </svg>
    );
  }

  return (
    <svg viewBox="0 0 120 76" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-mini" aria-hidden="true">
      <ellipse cx="46" cy="20" rx="28" ry="8" fill="var(--amber-soft)" stroke="var(--amber)" strokeWidth="1.4" />
      <path d="M18 20V36C18 40.4 30.5 44 46 44C61.5 44 74 40.4 74 36V20" stroke="var(--amber)" strokeWidth="1.4" />
      <path d="M18 36V52C18 56.4 30.5 60 46 60C61.5 60 74 56.4 74 52V36" stroke="var(--amber)" strokeWidth="1.4" />
      <rect x="72" y="28" width="40" height="32" rx="7" fill="var(--surface)" stroke="var(--border-strong)" strokeWidth="1.3" />
      <path d="M80 49L88 41L95 45L104 35" stroke="var(--green)" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function EcosystemVector({ kind }) {
  if (kind === 'tools') {
    return (
      <svg viewBox="0 0 140 72" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-eco" aria-hidden="true">
        <rect x="6" y="8" width="128" height="56" rx="10" fill="var(--bg-subtle)" stroke="var(--border)" />
        <rect x="16" y="18" width="48" height="36" rx="6" fill="#0f172a" />
        <rect x="23" y="26" width="24" height="4" rx="2" fill="#818cf8" />
        <rect x="23" y="34" width="32" height="4" rx="2" fill="#22d3ee" />
        <rect x="23" y="42" width="18" height="4" rx="2" fill="#34d399" />
        <rect x="74" y="18" width="50" height="14" rx="5" fill="var(--surface)" stroke="var(--border)" />
        <circle cx="84" cy="25" r="3" fill="var(--accent)" />
        <rect x="92" y="23" width="24" height="4" rx="2" fill="var(--text-muted)" />
        <rect x="74" y="38" width="50" height="16" rx="5" fill="var(--accent-soft)" />
        <rect x="82" y="44" width="34" height="4" rx="2" fill="var(--accent)" />
      </svg>
    );
  }

  if (kind === 'study') {
    return (
      <svg viewBox="0 0 140 72" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-eco" aria-hidden="true">
        <rect x="6" y="8" width="128" height="56" rx="10" fill="var(--bg-subtle)" stroke="var(--border)" />
        <path d="M22 18H66C68.2 18 70 19.8 70 22V54C64 50 56 50 50 54H22V18Z" fill="var(--surface)" stroke="var(--border-strong)" />
        <path d="M118 18H74C71.8 18 70 19.8 70 22V54C76 50 84 50 90 54H118V18Z" fill="var(--surface)" stroke="var(--border-strong)" />
        <rect x="30" y="27" width="30" height="4" rx="2" fill="var(--green)" />
        <rect x="30" y="35" width="24" height="4" rx="2" fill="var(--border-strong)" />
        <rect x="30" y="43" width="28" height="4" rx="2" fill="var(--border-strong)" />
        <rect x="80" y="27" width="28" height="4" rx="2" fill="var(--cyan)" />
        <rect x="80" y="35" width="22" height="4" rx="2" fill="var(--border-strong)" />
        <rect x="80" y="43" width="26" height="4" rx="2" fill="var(--border-strong)" />
      </svg>
    );
  }

  return (
    <svg viewBox="0 0 140 72" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-eco" aria-hidden="true">
      <rect x="6" y="8" width="128" height="56" rx="10" fill="var(--bg-subtle)" stroke="var(--border)" />
      <rect x="16" y="16" width="108" height="40" rx="7" fill="var(--surface)" stroke="var(--border)" />
      <rect x="24" y="24" width="54" height="5" rx="2.5" fill="var(--cyan)" />
      <rect x="24" y="34" width="42" height="4" rx="2" fill="var(--border-strong)" />
      <rect x="24" y="43" width="60" height="4" rx="2" fill="var(--border-strong)" />
      <circle cx="104" cy="36" r="12" fill="var(--green-soft)" />
      <path d="M99 36L102.5 39.5L109.5 32.5" stroke="var(--green)" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function ConsultationVector() {
  return (
    <svg viewBox="0 0 200 120" fill="none" xmlns="http://www.w3.org/2000/svg" className="vector-cta" aria-hidden="true">
      <rect x="12" y="14" width="124" height="72" rx="14" fill="var(--surface)" stroke="var(--border-strong)" strokeWidth="1.4" />
      <circle cx="34" cy="38" r="10" fill="var(--accent-soft)" />
      <circle cx="34" cy="38" r="4.5" fill="var(--accent)" />
      <rect x="52" y="31" width="68" height="6" rx="3" fill="var(--text)" opacity="0.75" />
      <rect x="52" y="42" width="50" height="5" rx="2.5" fill="var(--text-muted)" opacity="0.65" />
      <rect x="24" y="59" width="96" height="16" rx="8" fill="var(--green-soft)" />
      <rect x="34" y="65" width="58" height="4" rx="2" fill="var(--green)" />

      <rect x="100" y="56" width="88" height="50" rx="12" fill="var(--surface-2)" stroke="var(--cyan)" strokeWidth="1.4" />
      <rect x="112" y="68" width="56" height="5" rx="2.5" fill="var(--cyan)" />
      <rect x="112" y="79" width="44" height="5" rx="2.5" fill="var(--border-strong)" />
      <circle cx="170" cy="86" r="8" fill="var(--accent)" />
      <path d="M167 86L173 86M170 83L173 86L170 89" stroke="#fff" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
