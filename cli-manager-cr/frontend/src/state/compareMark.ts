// "비교 대상으로 지정"한 파일·폴더 하나. 근거: spec/behavior/compare.md §2.
// 한쪽 패널에서 지정하고 다른 패널(다른 탭·서버·이 PC)에서 "…과 비교"를 고른다. 하나만 기억하고, 그 세션이 닫히면 없는 것으로 본다.
import { create } from 'zustand';
import { useWorkspace } from './workspace';

export interface CompareMark {
  sessionId: string;
  path: string;
  name: string;
  isDir: boolean;
}

interface MarkState {
  mark: CompareMark | null;
  setMark: (m: CompareMark | null) => void;
}

export const useCompareMark = create<MarkState>((set) => ({
  mark: null,
  setMark: (mark) => set({ mark }),
}));

/** 지금 쓸 수 있는 지정(그 세션이 아직 열려 있을 때만). */
export function liveMark(mark: CompareMark | null, sessions: Record<string, unknown>): CompareMark | null {
  return mark && sessions[mark.sessionId] ? mark : null;
}

export function currentMark(): CompareMark | null {
  return liveMark(useCompareMark.getState().mark, useWorkspace.getState().sessions);
}
