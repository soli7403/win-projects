// 설정 · AI 연결(MCP). claude CLI 같은 AI 도구가 이 PC 안에서 DariTerm 에 접속해 고른 세션의 출력을 읽게 한다.
// "AI 가 세션을 다루게 허용"을 켜면 세션마다 허용한 곳에 입력·실행·파일 전송도 한다(기본 꺼짐, D220).
// 근거: spec/ui/settings.md §9a, spec/behavior/mcp.md (D219·D220). 값은 store 설정이 아니라 mcp.* 채널로 읽고 쓴다(이 PC 전용).
import { useEffect, useState } from 'react';
import { Copy, RefreshCw } from 'lucide-react';
import { ToggleRow, Field, Segmented } from '../ui/Controls';
import { getBackend, errorMessage } from '../ipc/backend';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { loadMcp, configureMcp, resetMcpToken, MCP_TOOLS, MCP_LEVELS, MCP_ENVS, type McpStatus, type McpTool, type McpLevel } from '../state/mcp';
import { NumberField, Group } from './Settings';
import { t } from '../i18n';

/** 고르기 단추에 쓰는 도구 이름(제품 이름이라 번역하지 않는다, D221). */
const TOOL_NAMES: Record<McpTool, string> = { claude: 'Claude', gemini: 'Gemini', codex: 'Codex' };

export function SettingsMcp() {
  const [status, setStatus] = useState<McpStatus | null>(null);
  const [tool, setTool] = useState<McpTool>('claude');
  // 가리기 패턴은 치는 동안 따로 들고 있다가 칸을 벗어날 때 저장한다(한 줄에 정규식 하나).
  const [patterns, setPatterns] = useState<string | null>(null);
  const pushToast = useApp((s) => s.pushToast);
  const fail = (e: unknown) => pushToast({ kind: 'error', text: errorMessage(e) });

  useEffect(() => {
    let alive = true;
    loadMcp().then((s) => alive && setStatus(s)).catch(fail);
    return () => {
      alive = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (!status) return null;

  const change = (patch: Parameters<typeof configureMcp>[0]) => {
    configureMcp(patch).then(setStatus).catch(fail);
  };
  // 고른 도구의 등록 내용. commands 가 없는 옛 응답이면 claude 명령(command)을 쓴다.
  const command = status.commands?.[tool] ?? (tool === 'claude' ? status.command : '');
  // codex 는 명령이 아니라 config.toml 에 붙여 넣을 내용이다 (D221).
  const isConfig = tool === 'codex';
  const copyCommand = async () => {
    try {
      await getBackend().invoke('clip.writeText', [command]);
      pushToast({ kind: 'info', text: t(isConfig ? 'mcp.copiedConfig' : 'mcp.copied') });
    } catch (e) {
      fail(e);
    }
  };
  // SSH 로 접속한 서버에서 도는 AI 도구(VS Code Remote-SSH 등)가 이 PC 의 DariTerm 에 닿게 하는 리버스 터널 줄 (D222).
  // 이 PC 의 ~/.ssh/config 에서 그 서버의 Host 항목에 넣는다. 서버 쪽 포트도 같게 해 등록 명령의 주소를 그대로 쓴다.
  const tunnel = `RemoteForward ${status.port} 127.0.0.1:${status.port}`;
  const copyTunnel = async () => {
    try {
      await getBackend().invoke('clip.writeText', [tunnel]);
      pushToast({ kind: 'info', text: t('mcp.tunnelCopied') });
    } catch (e) {
      fail(e);
    }
  };
  const resetToken = async () => {
    const ok = await useUi.getState().confirm({ title: t('mcp.resetTitle'), body: t('mcp.resetAsk'), okText: t('mcp.resetOk'), danger: true });
    if (!ok) return;
    resetMcpToken().then(setStatus).catch(fail);
  };

  const state = !status.enabled ? t('mcp.stateOff') : status.listening ? t('mcp.stateOn', { addr: `127.0.0.1:${status.port}` }) : status.error || t('mcp.stateFailed');

  return (
    <>
      <div className="set-note">{t('mcp.intro')}</div>
      <Group>
        <ToggleRow title={t('mcp.enable')} desc={t('mcp.enableDesc')} checked={status.enabled} onChange={(v) => change({ enabled: v })} />
        <ToggleRow
          title={t('mcp.allSessions')}
          desc={t('mcp.allSessionsDesc')}
          checked={status.allSessions}
          disabled={!status.enabled}
          onChange={(v) => change({ allSessions: v })}
        />
      </Group>
      <Group>
        <ToggleRow title={t('mcp.control')} desc={t('mcp.controlDesc')} checked={status.control} disabled={!status.enabled} onChange={(v) => change({ control: v })} />
      </Group>
      {status.enabled && status.control && (
        <Field label={t('mcp.envLevels')} help={t('mcp.envLevelsHelp')}>
          <div className="mcp-envs">
            {MCP_ENVS.map((env) => (
              <label key={env} className="mcp-env">
                <span>{t(`env.${env}`)}</span>
                <select
                  className="input"
                  data-testid={`mcp-env-${env}`}
                  value={status.envLevels?.[env] ?? 'ask'}
                  onChange={(e) => change({ envLevels: { [env]: e.target.value as McpLevel } })}
                >
                  {MCP_LEVELS.map((lv) => (
                    <option key={lv} value={lv}>{t(`mcp.level.${lv}`)}</option>
                  ))}
                </select>
              </label>
            ))}
          </div>
        </Field>
      )}
      <Group>
        <ToggleRow title={t('mcp.mask')} desc={t('mcp.maskDesc')} checked={status.mask ?? true} disabled={!status.enabled} onChange={(v) => change({ mask: v })} />
      </Group>
      {status.enabled && (status.mask ?? true) && (
        <Field label={t('mcp.maskPatterns')} help={t('mcp.maskPatternsHelp')}>
          <textarea
            className="input mono mcp-mask"
            rows={3}
            spellCheck={false}
            aria-label={t('mcp.maskPatterns')}
            value={patterns ?? (status.maskPatterns ?? []).join('\n')}
            onChange={(e) => setPatterns(e.target.value)}
            onBlur={() => {
              if (patterns === null) return;
              const list = patterns.split('\n').map((v) => v.trim()).filter((v) => v !== '');
              setPatterns(null);
              change({ maskPatterns: list });
            }}
          />
          {(status.maskBad ?? []).length > 0 && (
            <div className="notice danger" role="note" data-testid="mcp-mask-bad">{t('mcp.maskBad', { list: (status.maskBad ?? []).join('   ') })}</div>
          )}
        </Field>
      )}
      <div className={`mcp-state${status.enabled && !status.listening ? ' failed' : status.listening ? ' on' : ''}`} role="status">
        {state}
      </div>
      <Field label={t('mcp.port')} help={t('mcp.portHelp')}>
        <NumberField label={t('mcp.port')} value={status.port} min={1024} max={65535} fallback={47821} width={110} onCommit={(v) => change({ port: v })} />
      </Field>
      {status.enabled && command && (
        <Field label={t('mcp.command')} help={t(`mcp.commandHelp.${tool}`)}>
          <div className="mcp-tools">
            <Segmented value={tool} options={MCP_TOOLS.map((v) => ({ value: v, label: TOOL_NAMES[v] }))} onChange={setTool} label={t('mcp.tool')} />
          </div>
          <textarea className="input mono mcp-command" readOnly rows={3} aria-label={t('mcp.command')} value={command} onFocus={(e) => e.currentTarget.select()} />
          <div className="set-row-btn">
            <button className="btn" type="button" onClick={() => void copyCommand()}>
              <Copy size={14} /> {t(isConfig ? 'mcp.copyConfig' : 'mcp.copy')}
            </button>
            <button className="btn" type="button" onClick={() => void resetToken()}>
              <RefreshCw size={14} /> {t('mcp.reset')}
            </button>
          </div>
        </Field>
      )}
      {status.enabled && command && (
        <Field label={t('mcp.tunnel')} help={t('mcp.tunnelHelp')}>
          <input className="input mono mcp-tunnel" readOnly aria-label={t('mcp.tunnel')} value={tunnel} onFocus={(e) => e.currentTarget.select()} />
          <div className="set-row-btn">
            <button className="btn" type="button" onClick={() => void copyTunnel()}>
              <Copy size={14} /> {t('mcp.tunnelCopy')}
            </button>
          </div>
        </Field>
      )}
      <div className="set-note">{t('mcp.shareHint')}</div>
      {status.control && <div className="set-note">{t('mcp.controlHint')}</div>}
      <div className="set-note">{t('mcp.warn')}</div>
    </>
  );
}
