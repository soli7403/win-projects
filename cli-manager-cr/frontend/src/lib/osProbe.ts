// 창 머리글의 서버 OS 표시·읽기 (ui/panes.md §2.8, D178).
import type { Host, HostOs, SessionInfo } from '../ipc/types';

/**
 * 확인 창에 보이는, 지금 창의 셸에 입력할 명령 줄. 백엔드 `internal/session/osprobe.go` 의 G_cszOsProbeCommand 와
 * 같아야 한다(osprobe_test.go 의 TestOsProbeCommandMatchesFrontend 가 확인한다). 앞의 공백은 셸 기록에 남지 않게.
 */
export const OS_PROBE_COMMAND = ` printf '%s\\n' __DT_OS_"B"__; grep -sE '^(NAME|VERSION_ID|PRETTY_NAME)=' /etc/os-release; uname -srm; printf '%s\\n' __DT_OS_"E"__`;

/** OS 버튼을 두는 세션인가: 셸에 명령을 입력할 수 있는 원격 세션(SSH·텔넷·시리얼). 로컬 터미널은 이 PC 라 두지 않는다. */
export function hasOsButton(info: SessionInfo | undefined): boolean {
  return !!info && info.protocol !== 'local';
}

/** 머리글에 보일 OS: 저장된 서버의 값 → 이 세션에서 읽은 값(빠른 접속) → 없음(undefined = "unknown"). */
export function shownOs(info: SessionInfo, host: Host | undefined): HostOs | undefined {
  if (host?.os?.name) return host.os;
  if (info.remoteOs) return { name: info.remoteOs, readAt: 0 };
  return undefined;
}
