// 파일 이름·첫 줄로 언어를 정하고, 그 언어의 색 입히기(구문 강조) 묶음을 필요할 때만 불러온다.
// 근거: spec/behavior/editor.md §4. 편집 창과 비교 창이 함께 쓴다.
import type { Extension } from '@codemirror/state';

export interface FileLang {
  /** 저장·시험에서 쓰는 이름. 'plain' 은 색 없음. */
  id: string;
  /** 상태 줄·메뉴에 보이는 이름(번역하지 않는다 — 'plain' 만 화면에서 문구로 바꾼다). */
  name: string;
  /** 확장자(점 없이, 소문자). */
  exts?: string[];
  /** 파일 이름 전체가 맞는 것(소문자). */
  names?: string[];
  /** 파일 이름이 이 글로 시작하는 것(소문자). 예: Dockerfile.dev */
  prefixes?: string[];
  /** 첫 줄의 `#!` 뒤에서 찾는 프로그램 이름. */
  shebang?: RegExp;
  load: () => Promise<Extension>;
}

const legacy = async (mode: Promise<Record<string, unknown>>, key: string): Promise<Extension> => {
  const [{ StreamLanguage }, m] = await Promise.all([import('@codemirror/language'), mode]);
  return StreamLanguage.define(m[key] as Parameters<typeof StreamLanguage.define>[0]);
};

export const PLAIN: FileLang = { id: 'plain', name: 'Plain Text', load: async () => [] };

/** 지원 언어. 앞에 있는 것이 먼저 맞는다. */
export const FILE_LANGS: FileLang[] = [
  PLAIN,
  {
    id: 'shell',
    name: 'Shell',
    exts: ['sh', 'bash', 'zsh', 'ksh', 'csh', 'profile', 'bashrc', 'zshrc'],
    names: ['.bashrc', '.bash_profile', '.bash_aliases', '.bash_logout', '.profile', '.zshrc', '.zprofile', '.kshrc', 'profile', 'bashrc'],
    shebang: /\b(ba|z|k|c|da|a)?sh\b/,
    load: () => legacy(import('@codemirror/legacy-modes/mode/shell'), 'shell'),
  },
  {
    id: 'python',
    name: 'Python',
    exts: ['py', 'pyw', 'pyi'],
    shebang: /\bpython[\d.]*\b/,
    load: async () => (await import('@codemirror/lang-python')).python(),
  },
  { id: 'perl', name: 'Perl', exts: ['pl', 'pm', 'cgi'], shebang: /\bperl\b/, load: () => legacy(import('@codemirror/legacy-modes/mode/perl'), 'perl') },
  { id: 'ruby', name: 'Ruby', exts: ['rb', 'rake', 'gemspec'], names: ['rakefile', 'gemfile'], shebang: /\bruby\b/, load: () => legacy(import('@codemirror/legacy-modes/mode/ruby'), 'ruby') },
  { id: 'lua', name: 'Lua', exts: ['lua'], shebang: /\blua\b/, load: () => legacy(import('@codemirror/legacy-modes/mode/lua'), 'lua') },
  {
    id: 'javascript',
    name: 'JavaScript',
    exts: ['js', 'mjs', 'cjs', 'jsx'],
    shebang: /\b(node|deno|bun)\b/,
    load: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true }),
  },
  {
    id: 'typescript',
    name: 'TypeScript',
    exts: ['ts', 'mts', 'cts', 'tsx'],
    load: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true, typescript: true }),
  },
  { id: 'json', name: 'JSON', exts: ['json', 'jsonc', 'json5', 'map'], load: async () => (await import('@codemirror/lang-json')).json() },
  { id: 'html', name: 'HTML', exts: ['html', 'htm', 'xhtml', 'vue', 'jsp', 'php', 'erb', 'ejs'], load: async () => (await import('@codemirror/lang-html')).html() },
  { id: 'css', name: 'CSS', exts: ['css', 'scss', 'less'], load: async () => (await import('@codemirror/lang-css')).css() },
  {
    id: 'xml',
    name: 'XML',
    exts: ['xml', 'xsd', 'xsl', 'xslt', 'svg', 'plist', 'pom', 'wsdl', 'csproj'],
    load: async () => (await import('@codemirror/lang-xml')).xml(),
  },
  { id: 'yaml', name: 'YAML', exts: ['yml', 'yaml'], load: async () => (await import('@codemirror/lang-yaml')).yaml() },
  { id: 'toml', name: 'TOML', exts: ['toml'], load: () => legacy(import('@codemirror/legacy-modes/mode/toml'), 'toml') },
  {
    id: 'ini',
    name: 'INI / conf',
    exts: ['ini', 'conf', 'cfg', 'cnf', 'properties', 'env', 'service', 'timer', 'socket', 'mount', 'repo', 'desktop'],
    names: ['.env', '.gitconfig', '.editorconfig', '.npmrc'],
    prefixes: ['.env.'],
    load: () => legacy(import('@codemirror/legacy-modes/mode/properties'), 'properties'),
  },
  { id: 'nginx', name: 'Nginx', names: ['nginx.conf'], load: () => legacy(import('@codemirror/legacy-modes/mode/nginx'), 'nginx') },
  { id: 'sql', name: 'SQL', exts: ['sql'], load: async () => (await import('@codemirror/lang-sql')).sql() },
  { id: 'markdown', name: 'Markdown', exts: ['md', 'markdown'], load: async () => (await import('@codemirror/lang-markdown')).markdown() },
  {
    id: 'dockerfile',
    name: 'Dockerfile',
    exts: ['dockerfile'],
    names: ['dockerfile', 'containerfile'],
    prefixes: ['dockerfile.'],
    load: () => legacy(import('@codemirror/legacy-modes/mode/dockerfile'), 'dockerFile'),
  },
  { id: 'powershell', name: 'PowerShell', exts: ['ps1', 'psm1', 'psd1'], load: () => legacy(import('@codemirror/legacy-modes/mode/powershell'), 'powerShell') },
  { id: 'go', name: 'Go', exts: ['go'], load: () => legacy(import('@codemirror/legacy-modes/mode/go'), 'go') },
  { id: 'rust', name: 'Rust', exts: ['rs'], load: () => legacy(import('@codemirror/legacy-modes/mode/rust'), 'rust') },
  { id: 'c', name: 'C / C++', exts: ['c', 'h', 'cc', 'cpp', 'cxx', 'hpp', 'hh'], load: () => legacy(import('@codemirror/legacy-modes/mode/clike'), 'cpp') },
  { id: 'java', name: 'Java', exts: ['java'], load: () => legacy(import('@codemirror/legacy-modes/mode/clike'), 'java') },
  { id: 'diff', name: 'Diff', exts: ['diff', 'patch'], load: () => legacy(import('@codemirror/legacy-modes/mode/diff'), 'diff') },
];

export function langById(id: string): FileLang {
  return FILE_LANGS.find((l) => l.id === id) ?? PLAIN;
}

/** 경로에서 파일 이름만(구분자 / 와 \ 모두). */
export function baseName(path: string): string {
  const cut = Math.max(path.lastIndexOf('/'), path.lastIndexOf('\\'));
  return cut >= 0 ? path.slice(cut + 1) : path;
}

/**
 * 파일 이름과 첫 줄로 언어를 정한다: 이름 전체 → 이름 앞부분 → 확장자 → 첫 줄의 `#!`. 모르면 색 없음.
 * 이름이 먼저다 — `nginx.conf` 는 확장자(conf)보다 이름이 더 정확하다.
 */
export function detectLang(path: string, firstLine = ''): FileLang {
  const name = baseName(path).toLowerCase();
  const byName = FILE_LANGS.find((l) => l.names?.includes(name) || l.prefixes?.some((p) => name.startsWith(p)));
  if (byName) return byName;
  const dot = name.lastIndexOf('.');
  if (dot > 0 || (dot === 0 && name.length > 1)) {
    const ext = name.slice(dot + 1);
    const byExt = FILE_LANGS.find((l) => l.exts?.includes(ext));
    if (byExt) return byExt;
  }
  if (firstLine.startsWith('#!')) {
    // `#!/usr/bin/env python3` 처럼 env 를 거치면 그 뒤의 이름을 본다.
    const line = firstLine.slice(2, 200);
    const byBang = FILE_LANGS.find((l) => l.shebang?.test(line));
    if (byBang) return byBang;
  }
  return PLAIN;
}
