// 인증·확인 요청 대화상자. 근거: spec/ui/dialogs.md §4.1~§4.3. 닫기(X·Esc·바깥)는 취소로 본다.
import { useEffect, useState, type FormEvent } from 'react';
import { Bot, FileCheck2, History, KeyRound, ShieldAlert, ShieldQuestion, User } from 'lucide-react';
import { useRequests, type UiRequest } from '../state/requests';
import { useApp } from '../state/app';
import { Modal } from '../ui/Modal';
import { Field } from '../ui/Controls';
import { Rich } from '../i18n/Rich';
import { t } from '../i18n';
import { formatBytes } from '../lib/sftpPath';

type Answer = (v: unknown) => void;

export function RequestDialogs() {
  const first = useRequests((s) => s.queue[0]);
  const answer = useRequests((s) => s.answer);
  if (!first) return null;
  // 호스트 키 요청의 취소는 거부(false), AI 승인 질문의 취소는 거절, 나머지는 입력 없음(null).
  const cancel = () => answer(first.kind === 'hostkey' ? false : first.kind === 'mcpApprove' ? { ok: false, remember: false } : null);
  return <RequestView key={first.requestId} req={first} onAnswer={answer} onCancel={cancel} />;
}

function RequestView({ req, onAnswer, onCancel }: { req: UiRequest; onAnswer: Answer; onCancel: () => void }) {
  switch (req.kind) {
    case 'hostkey': return <HostKeyView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
    case 'password': return <PasswordView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
    case 'keyboard': return <KeyboardView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
    case 'resume':
    case 'verify': return <ResumeView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
    case 'mcpApprove': return <McpApproveView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
    default: return <SingleView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
  }
}

function HostKeyView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'hostkey' }>; onAnswer: Answer; onCancel: () => void }) {
  if (!req.changed) {
    return (
      <Modal title={t('hk.newTitle')} icon={ShieldQuestion} iconColor="var(--accent)" size="sm" onClose={onCancel}
        foot={<><button className="btn" onClick={onCancel}>{t('hk.cancel')}</button><button className="btn primary" autoFocus onClick={() => onAnswer(true)}>{t('hk.trust')}</button></>}>
        <div style={{ lineHeight: 1.7 }}>
          <Rich text={t('hk.newBody', { session: req.sessionTitle, host: req.hostPort })} />
        </div>
        <Field label={t('hk.fingerprint', { type: req.keyType })}><div className="detail-box">{req.fingerprint}</div></Field>
      </Modal>
    );
  }
  return (
    <Modal title={t('hk.changedTitle')} icon={ShieldAlert} iconColor="var(--danger)" size="sm" onClose={onCancel}
      foot={<><button className="btn" onClick={onCancel}>{t('hk.cancel')}</button><button className="btn danger" onClick={() => onAnswer(true)}>{t('hk.connectAnyway')}</button></>}>
      <div className="notice danger">
        <Rich text={t('hk.changedBody', { session: req.sessionTitle, host: req.hostPort })} />
      </div>
      <Field label={t('hk.fingerprint', { type: req.keyType })}><div className="detail-box">{req.fingerprint}</div></Field>
      {req.oldFingerprint && <Field label={t('hk.oldFingerprint')}><div className="detail-box faint">{req.oldFingerprint}</div></Field>}
    </Modal>
  );
}

function PasswordView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'password' }>; onAnswer: Answer; onCancel: () => void }) {
  const [pw, setPw] = useState('');
  const vaultOpen = useApp((s) => !!s.vault?.unlocked);
  const [save, setSave] = useState(vaultOpen);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    onAnswer({ password: pw, save: vaultOpen && save && req.allowSave });
  };
  return (
    <Modal title={t('auth.pwTitle')} icon={KeyRound} size="sm" onClose={onCancel}
      foot={<><button className="btn" type="button" onClick={onCancel}>{t('common.cancel')}</button><button className="btn primary" type="submit" form="pw-form">{t('common.ok')}</button></>}>
      <form id="pw-form" onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div className="faint">[{req.sessionTitle}]</div>
        {req.reason && <div className="notice info" role="note" data-testid="pw-reason" style={{ lineHeight: 1.6 }}>{req.reason}</div>}
        {req.failed && <div className="err-text">{t('auth.failed')}</div>}
        <Field label={req.prompt || t('cred.password')}>
          <input className="input" type="password" autoFocus value={pw} onChange={(e) => setPw(e.target.value)} />
        </Field>
        {req.allowSave && (
          <label style={{ display: 'flex', gap: 8, alignItems: 'center', opacity: vaultOpen ? 1 : 0.5 }}>
            <input type="checkbox" disabled={!vaultOpen} checked={vaultOpen && save} onChange={(e) => setSave(e.target.checked)} />
            {t('auth.save')}{vaultOpen ? '' : t('auth.saveLocked')}
          </label>
        )}
      </form>
    </Modal>
  );
}

/** 크기 표시: "3.0 MB (3,145,728 B)". */
function sizeText(n: number): string {
  return `${formatBytes(n)} (${n.toLocaleString('en-US')} B)`;
}

/**
 * 이어 보내기 질문(D176, spec/ui/dialogs.md §4.4).
 * resume: 남은 파일을 이을지([이어서 전송]) 지우고 새로 보낼지. verify: 서버가 checksum 을 못 구할 때 다시 읽어 확인할지.
 * 답은 {choice, all}. 닫기(X·Esc·바깥)는 답 없음(null) — 그 파일을 멈추고 남은 파일을 그대로 둔다.
 */
function ResumeView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'resume' | 'verify' }>; onAnswer: Answer; onCancel: () => void }) {
  const [all, setAll] = useState(false);
  const isResume = req.kind === 'resume';
  const reply = (choice: string) => onAnswer({ choice, all: req.multi && all });
  return (
    <Modal title={t(isResume ? 'resume.title' : 'verify.title')} icon={isResume ? History : FileCheck2} size="sm" onClose={onCancel}
      foot={
        <>
          <button className="btn" onClick={() => reply(isResume ? 'fresh' : 'skip')}>{t(isResume ? 'resume.fresh' : 'verify.no')}</button>
          <button className="btn primary" autoFocus onClick={() => reply(isResume ? 'resume' : 'verify')}>{t(isResume ? 'resume.continue' : 'verify.yes')}</button>
        </>
      }>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div className="faint">[{req.sessionTitle}]</div>
        <div className="selectable" style={{ lineHeight: 1.7 }}>{t(isResume ? 'resume.body' : 'verify.body', { name: req.name })}</div>
        <div className="detail-box" data-testid="resume-sizes">{t('resume.sizes', { src: sizeText(req.srcSize), dst: sizeText(req.dstSize) })}</div>
        <div style={{ lineHeight: 1.7 }}>{t(isResume ? 'resume.ask' : 'verify.detail')}</div>
        {req.multi && (
          <label style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            <input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} />
            {t('resume.all')}
          </label>
        )}
      </div>
    </Modal>
  );
}

/**
 * AI 연결(MCP)의 승인 질문(D220, spec/behavior/mcp.md §7). AI 도구가 세션에 입력·실행·파일 전송·열기·닫기를 하려 할 때 뜬다.
 * 기본 초점은 [거절]에 둔다 — 터미널에 치던 Enter 가 승인으로 새지 않게. 바깥을 눌러도 닫히지 않는다.
 * 답은 {ok, remember}. 닫기(X·Esc)는 거절.
 */
/** 승인 창이 뜬 뒤 [허용]이 켜지기까지(ms). */
export const MCP_APPROVE_ARM_MS = 800;
/** 이보다 긴 글이면 "끝까지 확인하세요"를 보인다(글자 수). */
const MCP_APPROVE_LONG = 200;

function McpApproveView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'mcpApprove' }>; onAnswer: Answer; onCancel: () => void }) {
  const [remember, setRemember] = useState(false);
  // 창이 뜬 직후에는 [허용]을 잠근다 — 앞 창을 누르던 손이 새로 뜬 요청을 허용하지 않게.
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setArmed(true), MCP_APPROVE_ARM_MS);
    return () => clearTimeout(timer);
  }, []);
  const waiting = useRequests((s) => s.queue.filter((r) => r.kind === 'mcpApprove').length - 1);
  const answerFor = useRequests((s) => s.answerFor);
  void onAnswer;
  const reply = (ok: boolean) => answerFor(req.requestId, { ok, remember: ok && req.canRemember && remember });
  const bodies = { type: 'mcp.approve.type', run: 'mcp.approve.run', list: 'mcp.approve.list', read: 'mcp.approve.read', upload: 'mcp.approve.upload', download: 'mcp.approve.download', open: 'mcp.approve.open', close: 'mcp.approve.close', interrupt: 'mcp.approve.interrupt', transfer: 'mcp.approve.transfer' } as const;
  const body = bodies[req.action as keyof typeof bodies] ?? bodies.run;
  const prod = req.env === 'prod';
  const warn = prod || req.danger;
  return (
    <Modal title={t('mcp.approve.title')} icon={warn ? ShieldAlert : Bot} iconColor={warn ? 'var(--danger)' : 'var(--accent)'} size="sm" onClose={onCancel} dismissOnOverlay={false}
      foot={
        <>
          <button className="btn" autoFocus data-testid="mcp-deny" onClick={() => reply(false)}>{t('mcp.approve.deny')}</button>
          <button className={warn ? 'btn danger' : 'btn primary'} data-testid="mcp-allow" disabled={!armed} onClick={() => reply(true)}>{t('mcp.approve.allow')}</button>
        </>
      }>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }} data-testid="mcp-approve">
        <div style={{ lineHeight: 1.7 }}>{t(body)}</div>
        <div className="faint selectable">
          {req.sessionTitle ? `[${req.sessionTitle}] ` : ''}{req.target}{req.env && req.env !== 'none' ? ` · ${req.env}` : ''}
        </div>
        {req.detail && <div className="detail-box selectable" data-testid="mcp-approve-detail" style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-all', maxHeight: 180, overflow: 'auto' }}>{req.detail}</div>}
        {req.detail.length > MCP_APPROVE_LONG && <div className="notice info" role="note" data-testid="mcp-approve-long">{t('mcp.approve.long', { n: req.detail.length })}</div>}
        {waiting > 0 && <div className="faint" data-testid="mcp-approve-waiting">{t('mcp.approve.waiting', { n: waiting })}</div>}
        {prod && <div className="notice danger" role="note" data-testid="mcp-approve-prod">{t('mcp.approve.prod')}</div>}
        {req.danger && <div className="notice danger" role="note" data-testid="mcp-approve-danger">{t('mcp.approve.danger')}</div>}
        {req.toProgram && <div className="notice info" role="note" data-testid="mcp-approve-program">{t('mcp.approve.toProgram')}</div>}
        {req.exitMark && <div className="faint" role="note" data-testid="mcp-approve-exitmark">{t('mcp.approve.exitMark')}</div>}
        {req.canRemember && (
          <label style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            <input type="checkbox" data-testid="mcp-remember" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
            {t('mcp.approve.remember', { word: req.rememberWord ?? '' })}
          </label>
        )}
      </div>
    </Modal>
  );
}

function KeyboardView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'keyboard' }>; onAnswer: Answer; onCancel: () => void }) {
  const [vals, setVals] = useState<string[]>(req.prompts.map(() => ''));
  const submit = (e: FormEvent) => {
    e.preventDefault();
    onAnswer(vals);
  };
  return (
    <Modal title={req.name || t('auth.kbTitle')} icon={KeyRound} size="sm" onClose={onCancel}
      foot={<><button className="btn" type="button" onClick={onCancel}>{t('common.cancel')}</button><button className="btn primary" type="submit" form="kb-form">{t('common.ok')}</button></>}>
      <form id="kb-form" onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div className="faint">[{req.sessionTitle}]</div>
        {req.instructions && <div>{req.instructions}</div>}
        {req.prompts.map((p, i) => (
          <Field key={i} label={p.prompt}>
            <input className="input" type={p.echo ? 'text' : 'password'} autoFocus={i === 0} value={vals[i]} onChange={(e) => setVals(vals.map((v, j) => (j === i ? e.target.value : v)))} />
          </Field>
        ))}
      </form>
    </Modal>
  );
}

function SingleView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'passphrase' | 'username' }>; onAnswer: Answer; onCancel: () => void }) {
  const [val, setVal] = useState('');
  const isUser = req.kind === 'username';
  const submit = (e: FormEvent) => {
    e.preventDefault();
    onAnswer(val);
  };
  return (
    <Modal title={isUser ? t('auth.userTitle') : t('auth.passphraseTitle')} icon={isUser ? User : KeyRound} size="sm" onClose={onCancel}
      foot={<><button className="btn" type="button" onClick={onCancel}>{t('common.cancel')}</button><button className="btn primary" type="submit" form="single-form">{t('common.ok')}</button></>}>
      <form id="single-form" onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div className="faint">[{req.sessionTitle}]</div>
        {!isUser && <div className="faint small">{t('auth.keyProtected')}</div>}
        <Field label={isUser ? t('auth.account') : undefined}>
          <input className="input" type={isUser ? 'text' : 'password'} autoFocus value={val} onChange={(e) => setVal(e.target.value)} />
        </Field>
      </form>
    </Modal>
  );
}
