// 서버 편집 · "AI 연결" 탭 (SSH 만). 근거: spec/ui/host-editor.md §1.4b (D237).
// 이 서버에서 도는 AI 도구가 이 PC 의 DariTerm(AI 연결, MCP)에 닿으려면 SSH 원격 포워딩(RemoteForward)이 필요하다.
// 포트 포워딩 탭에서 종류·주소·포트를 맞춰 넣는 대신 여기서 한 번에 켠다. 저장되는 것은 포워딩 목록의 `mcp: true` 한 줄이다.
import { useEffect, useState } from 'react';
import { Copy } from 'lucide-react';
import type { Forward } from '../ipc/types';
import { getBackend, errorMessage } from '../ipc/backend';
import { useApp } from '../state/app';
import { loadMcp, MCP_TOOLS, type McpStatus, type McpTool } from '../state/mcp';
import { Field, Segmented, Switch } from '../ui/Controls';
import { t } from '../i18n';

/** AI 연결의 기본 포트(백엔드 G_ciMcpPortDefault 와 같다) — 상태를 아직 못 읽었을 때만 쓴다. */
export const MCP_PORT_DEFAULT = 47821;
const TOOL_NAMES: Record<McpTool, string> = { claude: 'Claude', gemini: 'Gemini', codex: 'Codex' };
const isLoopback = (host?: string | null) => ['127.0.0.1', 'localhost', '::1', '[::1]', ''].includes((host ?? '').trim().toLowerCase());
const validPort = (n: number) => Number.isInteger(n) && n >= 1 && n <= 65535;

/**
 * AI 연결용 포워딩을 켠다. 손으로 넣어 둔 같은 뜻의 줄이 있으면 새로 더하지 않고 그 줄을 바꾼다(겹치면 둘째가 실패한다):
 *   - R 이고 대상이 이 PC(루프백)의 AI 연결 포트인 줄
 *   - L 이고 듣는 쪽·대상이 모두 루프백의 AI 연결 포트인 줄 — R 을 넣으려다 종류를 L 로 둔 실수(AI 연결이 그 포트를 쓰고 있어 실패한다).
 *     대상이 다른 L(예: 47821 → db:5432)은 사용자가 일부러 넣은 것이니 건드리지 않는다.
 * 같은 뜻의 줄이 여럿이면 첫 줄만 바꾸고 나머지는 뺀다(남기면 서로 부딪친다).
 */
export function enableMcpForward(rows: Forward[], mcpPort: number): Forward[] {
  if (rows.some((r) => r.mcp)) return rows;
  const same = (r: Forward) =>
    isLoopback(r.destHost) && r.destPort === mcpPort && (r.type === 'R' || (r.type === 'L' && isLoopback(r.bindHost) && r.bindPort === mcpPort));
  const made = (id: string, bindPort: number): Forward => ({ id, type: 'R', bindHost: '127.0.0.1', bindPort, destHost: '127.0.0.1', destPort: mcpPort, mcp: true });
  const at = rows.findIndex(same);
  if (at < 0) return [...rows, made(crypto.randomUUID(), mcpPort)];
  const old = rows[at];
  return rows
    .filter((r, i) => i === at || !same(r))
    .map((r) => (r === old ? made(old.id, old.type === 'R' && validPort(old.bindPort) ? old.bindPort : mcpPort) : r));
}

/** 서버 쪽 포트 입력: 숫자만, 65535 까지. 비우면 0(= 이 PC 의 AI 연결 포트와 같게). AI 연결 탭과 포트 포워딩 탭이 같이 쓴다. */
export function mcpPortInput(text: string): number {
  return Math.min(65535, Number(text.replace(/\D/g, '')) || 0);
}

/** 등록 내용의 주소를 서버 쪽 포트로 바꾼다(서버에서는 서버 쪽 포트로 접속한다). */
export function commandForServer(command: string, pcPort: number, serverPort: number): string {
  return pcPort === serverPort ? command : command.split(`127.0.0.1:${pcPort}`).join(`127.0.0.1:${serverPort}`);
}

export function HostAiTab({ rows, onChange }: { rows: Forward[]; onChange: (rows: Forward[]) => void }) {
  const [status, setStatus] = useState<McpStatus | null>(null);
  const [tool, setTool] = useState<McpTool>('claude');
  const pushToast = useApp((s) => s.pushToast);

  useEffect(() => {
    let alive = true;
    loadMcp()
      .then((s) => alive && setStatus(s))
      .catch(() => undefined); // 못 읽어도 켜고 끄는 것은 된다(포트는 기본값, 연결할 때 실제 포트로 정해진다)
    return () => {
      alive = false;
    };
  }, []);

  const pcPort = status?.port ?? MCP_PORT_DEFAULT;
  const row = rows.find((r) => r.mcp);
  const serverPort = row && validPort(row.bindPort) ? row.bindPort : pcPort;
  const command = status?.enabled ? (status.commands?.[tool] ?? (tool === 'claude' ? status.command : '')) : '';
  const shown = command ? commandForServer(command, pcPort, serverPort) : '';
  const isConfig = tool === 'codex';
  const copy = async () => {
    try {
      await getBackend().invoke('clip.writeText', [shown]);
      pushToast({ kind: 'info', text: t(isConfig ? 'mcp.copiedConfig' : 'mcp.copied') });
    } catch (e) {
      pushToast({ kind: 'error', text: errorMessage(e) });
    }
  };

  return (
    <>
      <div className="notice info" data-testid="host-ai-intro">{t('hostAi.intro')}</div>
      <div className="toggle-row">
        <div>
          <div className="t-title">{t('hostAi.enable')}</div>
          <div className="t-desc">{t('hostAi.enableDesc', { port: serverPort })}</div>
        </div>
        <Switch checked={!!row} onChange={(on) => onChange(on ? enableMcpForward(rows, pcPort) : rows.filter((r) => !r.mcp))} label={t('hostAi.enable')} />
      </div>
      {row && (
        <>
          {status && !status.enabled && <div className="notice warn" role="note" data-testid="host-ai-off">{t('hostAi.off')}</div>}
          {status?.enabled && !status.listening && (
            <div className="notice warn" role="note" data-testid="host-ai-deaf">{t('hostAi.notListening')}{status.error ? ` (${status.error})` : ''}</div>
          )}
          <Field label={t('hostAi.port')} help={t('hostAi.portHelp', { port: pcPort })}>
            <input
              className="input"
              style={{ width: 110 }}
              inputMode="numeric"
              aria-label={t('hostAi.port')}
              value={row.bindPort ? String(row.bindPort) : ''}
              onChange={(e) => onChange(rows.map((r) => (r.id === row.id ? { ...r, bindPort: mcpPortInput(e.target.value) } : r)))}
            />
          </Field>
          {shown && (
            <Field label={t('hostAi.command')} help={t('hostAi.commandHelp')}>
              <div className="mcp-tools">
                <Segmented value={tool} options={MCP_TOOLS.map((v) => ({ value: v, label: TOOL_NAMES[v] }))} onChange={setTool} label={t('mcp.tool')} />
              </div>
              <textarea className="input mono mcp-command" readOnly rows={3} aria-label={t('hostAi.command')} value={shown} onFocus={(e) => e.currentTarget.select()} />
              <div className="set-row-btn">
                <button className="btn" type="button" onClick={() => void copy()}>
                  <Copy size={14} /> {t(isConfig ? 'mcp.copyConfig' : 'mcp.copy')}
                </button>
              </div>
            </Field>
          )}
          <div className="notice info">{t('hostAi.note')}</div>
        </>
      )}
    </>
  );
}
