import { StrictMode, Suspense, lazy } from 'react';
import { createRoot } from 'react-dom/client';
import './styles/app.css';
import { App } from './App';
import { MonitorApp } from './screens/MonitorWindow';
import { MergedLogApp } from './screens/MergedLogWindow';
import { installHelpCapture } from './lib/helpCapture';

// 도움말 그림 자동 캡처 때만(데모 프로필의 화면 저장소 표시) 화면을 여는 손잡이를 단다. D158.
installHelpCapture();

// 편집 창·비교 창은 편집기 부품(CodeMirror)이 커서 그 창을 열 때만 불러온다 — 본창 묶음에 넣지 않는다(D232).
const EditorApp = lazy(() => import('./screens/EditorWindow').then((m) => ({ default: m.EditorApp })));
const CompareApp = lazy(() => import('./screens/CompareWindow').then((m) => ({ default: m.CompareApp })));

// 같은 화면 코드로 다섯 창을 연다: 본창, 모니터 창(?view=monitor, D183), 통합 로그 창(?view=mergedlog, D188),
// 편집 창(?view=editor)·비교 창(?view=compare).
const view = new URLSearchParams(window.location.search).get('view');

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Suspense fallback={null}>
      {view === 'monitor' ? <MonitorApp /> : view === 'mergedlog' ? <MergedLogApp /> : view === 'editor' ? <EditorApp /> : view === 'compare' ? <CompareApp /> : <App />}
    </Suspense>
  </StrictMode>,
);
