// 파일 인코딩 이름(백엔드 textenc 의 값)을 화면에 보이는 이름으로. 편집 창·비교 창이 함께 쓴다.

/** 백엔드가 목록을 주기 전에 쓰는 기본 목록(internal/textenc 의 G_cslFileEncodings 와 같은 순서). */
export const FILE_ENCODINGS = ['utf-8', 'utf-8-bom', 'utf-16le', 'utf-16be', 'cp949', 'shift_jis', 'euc-jp', 'gbk', 'big5', 'latin1'];

const NAMES: Record<string, string> = {
  'utf-8': 'UTF-8',
  'utf-8-bom': 'UTF-8 BOM',
  'utf-16le': 'UTF-16 LE',
  'utf-16be': 'UTF-16 BE',
  cp949: 'CP949 (EUC-KR)',
  shift_jis: 'Shift_JIS',
  'euc-jp': 'EUC-JP',
  gbk: 'GBK (GB2312)',
  big5: 'Big5',
  latin1: 'Latin-1',
};

export function encodingName(id: string): string {
  return NAMES[id] ?? id;
}

export function eolName(eol: string): string {
  return eol === 'crlf' ? 'CRLF' : 'LF';
}
