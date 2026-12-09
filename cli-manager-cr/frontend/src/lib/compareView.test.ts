import { describe, expect, it } from 'vitest';
import { asciiOf, bytesOf, hexByte, hexRows, joinRel, treeRows, type TreeEntry } from './compareView';

const E = (path: string, status: TreeEntry['status'], isDir = false): TreeEntry => ({ path, status, isDir, sizeA: 1, sizeB: 1 });

describe('treeRows', () => {
  const entries = [E('a.txt', 'same'), E('conf', 'same', true), E('conf/app.yml', 'diff'), E('conf/deep', 'same', true), E('conf/deep/x', 'same'), E('lib', 'same', true), E('lib/y', 'same'), E('only', 'onlyA'), E('link', 'skip')];
  it('아래에 다른 것이 있는 폴더를 표시한다', () => {
    const rows = treeRows(entries, false);
    expect(rows).toHaveLength(entries.length);
    const by = Object.fromEntries(rows.map((r) => [r.path, r]));
    expect(by['conf'].differs).toBe(true);
    expect(by['conf/deep'].differs).toBe(false);
    expect(by['lib'].differs).toBe(false);
    expect(by['conf/app.yml']).toMatchObject({ name: 'app.yml', depth: 1, differs: true });
    expect(by['link'].differs).toBe(false);
  });
  it('다른 것만 보기', () => {
    expect(treeRows(entries, true).map((r) => r.path)).toEqual(['conf', 'conf/app.yml', 'only']);
  });
});

describe('joinRel', () => {
  it('서버 경로와 Windows 경로', () => {
    expect(joinRel('/etc/app', 'conf/a.yml')).toBe('/etc/app/conf/a.yml');
    expect(joinRel('/etc/app/', 'a')).toBe('/etc/app/a');
    expect(joinRel('/', 'a')).toBe('/a');
    expect(joinRel('C:\\work\\app', 'conf/a.yml')).toBe('C:\\work\\app\\conf\\a.yml');
    expect(joinRel('C:\\', 'a')).toBe('C:\\a');
  });
});

describe('hex', () => {
  it('base64 와 16진수 줄', () => {
    const a = bytesOf(btoa('ABCDEFGHIJKLMNOPQRST'));
    const b = bytesOf(btoa('ABCxEFGHIJKLMNOPQR'));
    expect(a.length).toBe(20);
    const rows = hexRows(a, b, 0x100);
    expect(rows).toHaveLength(2);
    expect(rows[0].offset).toBe(0x100);
    expect([...rows[0].diff]).toEqual([3]);
    expect(rows[1].offset).toBe(0x110);
    // 둘째 줄: 16·17번째는 같고, 18·19번째는 다른 쪽에 없다
    expect([...rows[1].diff]).toEqual([2, 3]);
    expect(hexByte(10)).toBe('0a');
    expect(asciiOf(65) + asciiOf(0) + asciiOf(200)).toBe('A..');
    expect(bytesOf('').length).toBe(0);
  });
});
