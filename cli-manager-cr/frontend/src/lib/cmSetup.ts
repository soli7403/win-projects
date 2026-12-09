// CodeMirror 6 공통 설정: 외형(앱 색 토큰), 언어별 색, 문구 번역, 기본 확장. 편집 창과 비교 창이 함께 쓴다.
// 근거: spec/ui/editor.md §2·§5, spec/ui/compare.md §3.
import { EditorState, type Extension } from '@codemirror/state';
import { EditorView, drawSelection, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars, keymap, lineNumbers } from '@codemirror/view';
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
import { HighlightStyle, bracketMatching, indentOnInput, syntaxHighlighting } from '@codemirror/language';
import { highlightSelectionMatches, search, searchKeymap } from '@codemirror/search';
import { tags as tg } from '@lezer/highlight';
import { t } from '../i18n';

/** 화면이 어두운 테마인지(문서의 data-theme). */
export function isDarkTheme(): boolean {
  return typeof document === 'undefined' || document.documentElement.dataset.theme !== 'light';
}

/** 외형. 색은 CSS 변수(tokens.css·editor.css)라 테마를 바꾸면 따라 바뀐다. */
export function cmTheme(): Extension {
  return EditorView.theme(
    {
      '&': { height: '100%', color: 'var(--fg)', backgroundColor: 'var(--bg)', fontSize: '13px' },
      '&.cm-focused': { outline: 'none' },
      '.cm-scroller': { fontFamily: 'var(--cm-font, var(--mono))', lineHeight: '1.5' },
      '.cm-content': { caretColor: 'var(--fg)' },
      '&.cm-focused .cm-cursor': { borderLeftColor: 'var(--fg)' },
      '.cm-gutters': { backgroundColor: 'var(--panel)', color: 'var(--fg-3)', borderRight: '1px solid var(--border)' },
      '.cm-activeLine': { backgroundColor: 'var(--cm-active-line)' },
      '.cm-activeLineGutter': { backgroundColor: 'var(--cm-active-line)', color: 'var(--fg-2)' },
      '.cm-selectionBackground, &.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground': { backgroundColor: 'var(--cm-selection)' },
      '.cm-selectionMatch': { backgroundColor: 'var(--cm-selection-match)' },
      '.cm-searchMatch': { backgroundColor: 'var(--cm-search)', outline: '1px solid var(--cm-search-line)' },
      '.cm-searchMatch.cm-searchMatch-selected': { backgroundColor: 'var(--cm-search-current)' },
      '.cm-matchingBracket, &.cm-focused .cm-matchingBracket': { backgroundColor: 'var(--accent-soft)', outline: '1px solid var(--border-strong)' },
      '.cm-panels': { backgroundColor: 'var(--panel)', color: 'var(--fg)' },
      '.cm-panels.cm-panels-top': { borderBottom: '1px solid var(--border)' },
      '.cm-panels.cm-panels-bottom': { borderTop: '1px solid var(--border)' },
      '.cm-panel.cm-search': { padding: '6px 28px 6px 8px', fontFamily: 'var(--font)', fontSize: '12px' },
      '.cm-panel.cm-search label': { fontSize: '12px', color: 'var(--fg-2)' },
      '.cm-panel.cm-gotoLine, .cm-panel.cm-dialog': { padding: '6px 8px', fontFamily: 'var(--font)', fontSize: '12px' },
      '.cm-textfield': {
        backgroundColor: 'var(--bg)',
        color: 'var(--fg)',
        border: '1px solid var(--border-strong)',
        borderRadius: '4px',
        padding: '3px 6px',
        fontSize: '12px',
      },
      '.cm-textfield:focus': { borderColor: 'var(--accent)', outline: 'none' },
      '.cm-button': {
        backgroundImage: 'none',
        backgroundColor: 'var(--panel-2)',
        color: 'var(--fg)',
        border: '1px solid var(--border-strong)',
        borderRadius: '4px',
        padding: '3px 8px',
        fontSize: '12px',
        cursor: 'pointer',
      },
      '.cm-button:hover': { backgroundColor: 'var(--hover)' },
      '.cm-button:active': { backgroundImage: 'none', backgroundColor: 'var(--active)' },
      '.cm-panel.cm-search [name=close]': { color: 'var(--fg-2)', fontSize: '16px', cursor: 'pointer' },
      '.cm-specialChar': { color: 'var(--danger)' },
      // 비교 창
      '&.cm-merge-a .cm-changedLine, .cm-deletedChunk': { backgroundColor: 'var(--cm-del-line)' },
      '&.cm-merge-b .cm-changedLine, .cm-inlineChangedLine': { backgroundColor: 'var(--cm-add-line)' },
      '&.cm-merge-a .cm-changedText, .cm-deletedChunk .cm-deletedText': { background: 'var(--cm-del-text)' },
      '&.cm-merge-b .cm-changedText': { background: 'var(--cm-add-text)' },
      '&.cm-merge-a .cm-changedLineGutter': { background: 'var(--danger)' },
      '&.cm-merge-b .cm-changedLineGutter': { background: 'var(--ok)' },
      '.cm-collapsedLines': {
        color: 'var(--fg-2)',
        background: 'var(--panel-2)',
        borderTop: '1px solid var(--border)',
        borderBottom: '1px solid var(--border)',
        fontFamily: 'var(--font)',
        fontSize: '12px',
        padding: '3px 12px',
        cursor: 'pointer',
      },
    },
    { dark: isDarkTheme() },
  );
}

/** 언어별 색. 색 값은 editor.css 의 --cm-* 변수(어두움·밝음). */
const HIGHLIGHT = HighlightStyle.define([
  { tag: [tg.comment, tg.meta], color: 'var(--cm-comment)', fontStyle: 'italic' },
  { tag: [tg.keyword, tg.modifier, tg.operatorKeyword, tg.controlKeyword, tg.definitionKeyword, tg.moduleKeyword], color: 'var(--cm-keyword)' },
  { tag: [tg.string, tg.special(tg.string), tg.character, tg.attributeValue], color: 'var(--cm-string)' },
  { tag: [tg.regexp, tg.escape, tg.url], color: 'var(--cm-regexp)' },
  { tag: [tg.number, tg.bool, tg.null, tg.atom, tg.unit, tg.color], color: 'var(--cm-number)' },
  { tag: [tg.function(tg.variableName), tg.function(tg.propertyName), tg.macroName, tg.labelName], color: 'var(--cm-function)' },
  { tag: [tg.typeName, tg.className, tg.namespace, tg.standard(tg.variableName)], color: 'var(--cm-type)' },
  { tag: [tg.tagName, tg.angleBracket], color: 'var(--cm-tag)' },
  { tag: [tg.attributeName, tg.propertyName, tg.definition(tg.propertyName)], color: 'var(--cm-attr)' },
  { tag: [tg.variableName, tg.definition(tg.variableName), tg.special(tg.variableName)], color: 'var(--cm-variable)' },
  { tag: [tg.operator, tg.punctuation, tg.bracket, tg.separator], color: 'var(--cm-punct)' },
  { tag: tg.heading, color: 'var(--cm-keyword)', fontWeight: 'bold' },
  { tag: tg.strong, fontWeight: 'bold' },
  { tag: tg.emphasis, fontStyle: 'italic' },
  { tag: tg.link, color: 'var(--cm-regexp)', textDecoration: 'underline' },
  { tag: tg.inserted, color: 'var(--ok)' },
  { tag: tg.deleted, color: 'var(--danger)' },
  { tag: tg.invalid, color: 'var(--danger)' },
]);

/** CodeMirror 가 보이는 영어 문구를 지금 언어로 바꾼다(찾기 패널·줄 이동·접힌 줄). */
export function cmPhrases(): Extension {
  return EditorState.phrases.of({
    Find: t('cm.find'),
    Replace: t('cm.replace'),
    next: t('cm.next'),
    previous: t('cm.previous'),
    all: t('cm.all'),
    'match case': t('cm.matchCase'),
    regexp: t('cm.regexp'),
    'by word': t('cm.byWord'),
    replace: t('cm.replaceOne'),
    'replace all': t('cm.replaceAll'),
    close: t('common.close'),
    'Go to line': t('cm.gotoLine'),
    go: t('cm.go'),
    'current match': t('cm.currentMatch'),
    'on line': t('cm.onLine'),
    'replaced $ matches': t('cm.replacedCount'),
    'replaced match on line $': t('cm.replacedLine'),
    '$ unchanged lines': t('cm.unchangedLines'),
    'Control character': t('cm.controlChar'),
  });
}

/** 편집 창·비교 창이 함께 쓰는 확장. 편집용(실행 취소·찾기·키)은 editable 일 때만 넣는다. */
export function cmBase(opts: { editable: boolean }): Extension[] {
  const out: Extension[] = [
    lineNumbers(),
    highlightSpecialChars(),
    drawSelection(),
    cmTheme(),
    cmPhrases(),
    syntaxHighlighting(HIGHLIGHT),
    highlightSelectionMatches(),
    search({ top: true }),
    keymap.of(searchKeymap),
  ];
  if (opts.editable) {
    out.push(history(), indentOnInput(), bracketMatching(), highlightActiveLine(), highlightActiveLineGutter(), keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]));
  } else {
    out.push(EditorState.readOnly.of(true), keymap.of(defaultKeymap));
  }
  return out;
}
