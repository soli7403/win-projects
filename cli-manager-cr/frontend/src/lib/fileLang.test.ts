import { describe, expect, it } from 'vitest';
import { FILE_LANGS, baseName, detectLang, langById } from './fileLang';

describe('detectLang', () => {
  it('확장자', () => {
    const cases: [string, string][] = [
      ['/srv/app/run.sh', 'shell'],
      ['/srv/app/main.py', 'python'],
      ['C:\\web\\index.HTML', 'html'],
      ['/var/www/site.css', 'css'],
      ['/var/www/app.js', 'javascript'],
      ['/var/www/app.tsx', 'typescript'],
      ['/etc/app/config.json', 'json'],
      ['/etc/app/config.yml', 'yaml'],
      ['/etc/my.cnf', 'ini'],
      ['/etc/systemd/system/app.service', 'ini'],
      ['/tmp/query.sql', 'sql'],
      ['/tmp/README.md', 'markdown'],
      ['/tmp/x.pl', 'perl'],
      ['/tmp/fix.patch', 'diff'],
      ['/tmp/notes.txt', 'plain'],
      ['/tmp/noext', 'plain'],
    ];
    for (const [path, id] of cases) expect([path, detectLang(path).id]).toEqual([path, id]);
  });
  it('파일 이름이 확장자보다 먼저', () => {
    expect(detectLang('/etc/nginx/nginx.conf').id).toBe('nginx');
    expect(detectLang('/app/Dockerfile').id).toBe('dockerfile');
    expect(detectLang('/app/Dockerfile.dev').id).toBe('dockerfile');
    expect(detectLang('/home/u/.bashrc').id).toBe('shell');
    expect(detectLang('/app/.env').id).toBe('ini');
    expect(detectLang('/app/.env.production').id).toBe('ini');
  });
  it('확장자가 없으면 첫 줄의 #!', () => {
    expect(detectLang('/usr/local/bin/deploy', '#!/bin/bash').id).toBe('shell');
    expect(detectLang('/usr/local/bin/deploy', '#!/usr/bin/env python3').id).toBe('python');
    expect(detectLang('/usr/local/bin/deploy', '#!/usr/bin/perl -w').id).toBe('perl');
    expect(detectLang('/usr/local/bin/deploy', '#!/usr/bin/env node').id).toBe('javascript');
    expect(detectLang('/usr/local/bin/deploy', 'echo hi').id).toBe('plain');
  });
  it('확장자가 있으면 #! 보다 확장자', () => {
    expect(detectLang('/x/tool.py', '#!/bin/sh').id).toBe('python');
  });
});

describe('언어 표', () => {
  it('id 가 겹치지 않고 모르는 id 는 plain', () => {
    const ids = FILE_LANGS.map((l) => l.id);
    expect(new Set(ids).size).toBe(ids.length);
    expect(langById('no-such').id).toBe('plain');
    expect(langById('html').name).toBe('HTML');
  });
  it('모든 언어 묶음이 불러와진다', async () => {
    for (const lang of FILE_LANGS) {
      const ext = await lang.load();
      expect([lang.id, ext !== undefined && ext !== null]).toEqual([lang.id, true]);
    }
  });
});

describe('baseName', () => {
  it('두 구분자 모두', () => {
    expect(baseName('/a/b/c.txt')).toBe('c.txt');
    expect(baseName('C:\\a\\b.txt')).toBe('b.txt');
    expect(baseName('plain')).toBe('plain');
  });
});
