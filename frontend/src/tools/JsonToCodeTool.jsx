import React, { useMemo, useState } from 'react';
import { Code2, Copy, Check, Sparkles } from 'lucide-react';
import SnippetBar from '../components/SnippetBar';

const SAMPLE_JSON = `{
  "order_id": 10492,
  "customer_name": "Aarav Sharma",
  "is_paid": true,
  "total_amount": 2499.5,
  "tags": ["ecommerce", "priority"],
  "shipping_address": {
    "city": "Pune",
    "postal_code": "411001"
  }
}`;

function toPascalCase(str) {
  const cleaned = String(str || 'Root')
    .replace(/[^a-zA-Z0-9]+/g, ' ')
    .trim();
  if (!cleaned) return 'Item';
  const out = cleaned
    .split(/\s+/)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join('');
  return /^[0-9]/.test(out) ? `Field${out}` : out;
}

function toCamelCase(str) {
  const pascal = toPascalCase(str);
  return pascal.charAt(0).toLowerCase() + pascal.slice(1);
}

function isPlainObject(v) {
  return v !== null && typeof v === 'object' && !Array.isArray(v);
}

function generateGoStructs(data, rootName) {
  const structs = [];
  const seen = new Set();

  function inferType(val, hint) {
    if (val === null) return 'any';
    if (typeof val === 'string') return 'string';
    if (typeof val === 'boolean') return 'bool';
    if (typeof val === 'number') return Number.isInteger(val) ? 'int64' : 'float64';
    if (Array.isArray(val)) {
      if (val.length === 0) return '[]any';
      const inner = inferType(val[0], `${hint}Item`);
      return `[]${inner}`;
    }
    if (isPlainObject(val)) {
      const name = toPascalCase(hint);
      visitObject(val, name);
      return name;
    }
    return 'any';
  }

  function visitObject(obj, name) {
    if (seen.has(name)) return;
    seen.add(name);
    const lines = [`type ${name} struct {`];
    Object.entries(obj).forEach(([k, v]) => {
      const fieldName = toPascalCase(k);
      const goType = inferType(v, fieldName);
      lines.push(`\t${fieldName} ${goType} \`json:"${k}"\``);
    });
    lines.push('}');
    structs.push(lines.join('\n'));
  }

  const root = toPascalCase(rootName || 'RootPayload');
  if (Array.isArray(data)) {
    const first = data.find(isPlainObject);
    if (first) {
      visitObject(first, root);
      return `// Slice root: []${root}\n\n${structs.join('\n\n')}`;
    }
    return `type ${root} []any`;
  }
  if (isPlainObject(data)) {
    visitObject(data, root);
    return structs.join('\n\n');
  }
  return `type ${root} ${inferType(data, root)}`;
}

function generateTypeScript(data, rootName) {
  const blocks = [];
  const seen = new Set();

  function inferType(val, hint) {
    if (val === null) return 'null';
    if (typeof val === 'string') return 'string';
    if (typeof val === 'boolean') return 'boolean';
    if (typeof val === 'number') return 'number';
    if (Array.isArray(val)) {
      if (val.length === 0) return 'unknown[]';
      return `${inferType(val[0], `${hint}Item`)}[]`;
    }
    if (isPlainObject(val)) {
      const name = toPascalCase(hint);
      visitObject(val, name);
      return name;
    }
    return 'unknown';
  }

  function visitObject(obj, name) {
    if (seen.has(name)) return;
    seen.add(name);
    const lines = [`export interface ${name} {`];
    Object.entries(obj).forEach(([k, v]) => {
      const safeKey = /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(k) ? k : JSON.stringify(k);
      lines.push(`  ${safeKey}: ${inferType(v, k)};`);
    });
    lines.push('}');
    blocks.push(lines.join('\n'));
  }

  const root = toPascalCase(rootName || 'RootPayload');
  if (Array.isArray(data)) {
    const first = data.find(isPlainObject);
    if (first) {
      visitObject(first, root);
      return `export type ${root}List = ${root}[];\n\n${blocks.join('\n\n')}`;
    }
    return `export type ${root} = ${inferType(data, root)};`;
  }
  if (isPlainObject(data)) {
    visitObject(data, root);
    return blocks.join('\n\n');
  }
  return `export type ${root} = ${inferType(data, root)};`;
}

function generatePhpDto(data, rootName) {
  const classes = [];
  const seen = new Set();

  function inferPhpType(val, hint) {
    if (val === null) return 'mixed';
    if (typeof val === 'string') return 'string';
    if (typeof val === 'boolean') return 'bool';
    if (typeof val === 'number') return Number.isInteger(val) ? 'int' : 'float';
    if (Array.isArray(val)) return 'array';
    if (isPlainObject(val)) {
      const name = toPascalCase(hint);
      visitObject(val, name);
      return name;
    }
    return 'mixed';
  }

  function visitObject(obj, name) {
    if (seen.has(name)) return;
    seen.add(name);
    const entries = Object.entries(obj);
    const lines = [`readonly class ${name}`, '{', '    public function __construct('];
    entries.forEach(([k, v], idx) => {
      const phpType = inferPhpType(v, k);
      const comma = idx < entries.length - 1 ? ',' : '';
      lines.push(`        public ${phpType} $${toCamelCase(k)}${comma}`);
    });
    lines.push('    ) {}', '}');
    classes.push(lines.join('\n'));
  }

  const root = toPascalCase(rootName || 'RootPayload');
  if (Array.isArray(data)) {
    const first = data.find(isPlainObject);
    if (first) visitObject(first, root);
    else return '<?php\n\ndeclare(strict_types=1);\n// Root JSON is a primitive array.';
  } else if (isPlainObject(data)) {
    visitObject(data, root);
  } else {
    return `<?php\n\ndeclare(strict_types=1);\n// Root scalar type: ${inferPhpType(data, root)}`;
  }
  return `<?php\n\ndeclare(strict_types=1);\n\n${classes.join('\n\n')}`;
}

export default function JsonToCodeTool() {
  const [input, setInput] = useState(SAMPLE_JSON);
  const [target, setTarget] = useState('go');
  const [rootName, setRootName] = useState('OrderPayload');
  const [copied, setCopied] = useState(false);

  const result = useMemo(() => {
    try {
      const parsed = JSON.parse(input);
      let code = '';
      if (target === 'go') code = generateGoStructs(parsed, rootName);
      else if (target === 'ts') code = generateTypeScript(parsed, rootName);
      else code = generatePhpDto(parsed, rootName);
      return { code, error: '' };
    } catch (e) {
      return { code: '', error: e.message };
    }
  }, [input, target, rootName]);

  const copyCode = async () => {
    if (!result.code) return;
    await navigator.clipboard.writeText(result.code);
    setCopied(true);
    setTimeout(() => setCopied(false), 1400);
  };

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Code2 size={18} color="#06b6d4" /> JSON to Go / TypeScript / PHP Converter
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Generate strongly typed Go structs, TypeScript interfaces, or PHP 8 readonly DTOs from nested JSON.
          </div>
        </div>

        <div className="toolbar-group">
          <div className="segmented">
            <button type="button" className={`seg-btn ${target === 'go' ? 'active' : ''}`} onClick={() => setTarget('go')}>
              Go Struct
            </button>
            <button type="button" className={`seg-btn ${target === 'ts' ? 'active' : ''}`} onClick={() => setTarget('ts')}>
              TypeScript
            </button>
            <button type="button" className={`seg-btn ${target === 'php' ? 'active' : ''}`} onClick={() => setTarget('php')}>
              PHP 8 DTO
            </button>
          </div>
          <input
            className="input"
            style={{ width: 150 }}
            value={rootName}
            onChange={(e) => setRootName(e.target.value)}
            placeholder="Root Type Name"
          />
          <button type="button" className="btn btn-sm" onClick={() => setInput(SAMPLE_JSON)}>
            <Sparkles size={13} /> Sample
          </button>
        </div>
      </div>

      {result.error && (
        <div className="alert alert-err" style={{ marginBottom: 14 }}>
          JSON Parse Error: {result.error}
        </div>
      )}

      <div className="split-2">
        <div className="panel">
          <div className="panel-header">
            <span className="panel-title">JSON Input</span>
            <button type="button" className="btn btn-sm btn-ghost" onClick={() => setInput('')}>
              Clear
            </button>
          </div>
          <textarea
            className="textarea"
            rows={15}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Paste JSON object or array..."
          />
        </div>

        <div className="panel">
          <div className="panel-header">
            <span className="panel-title">
              Generated {target === 'go' ? 'Go Structs' : target === 'ts' ? 'TypeScript Interfaces' : 'PHP 8 Readonly Classes'}
            </span>
            <button type="button" className="btn btn-sm" onClick={copyCode} disabled={!result.code}>
              {copied ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
              {copied ? 'Copied' : 'Copy'}
            </button>
          </div>
          <pre
            className="mono"
            style={{
              margin: 0,
              padding: 14,
              fontSize: 12.5,
              lineHeight: 1.6,
              overflowX: 'auto',
              minHeight: 320,
              color: 'var(--text)',
            }}
          >
            {result.code || '// Valid JSON will render generated types here.'}
          </pre>
        </div>
      </div>

      <SnippetBar
        toolSlug="json-to-code"
        currentInput={input}
        currentConfig={{ target, rootName }}
        onLoad={(val, cfg) => {
          setInput(val);
          if (cfg.target) setTarget(cfg.target);
          if (cfg.rootName) setRootName(cfg.rootName);
        }}
      />
    </div>
  );
}
