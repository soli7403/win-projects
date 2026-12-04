// 설정 4 · 연결. 근거: spec/ui/settings.md §4, spec/behavior/lifecycle.md §3.
// 세션 로그 항목은 "로그" 구역(SettingsLog.tsx)으로 옮겼다 (D120).
import { Field, ToggleRow } from '../ui/Controls';
import { NumberField, useSetting, Group } from './Settings';
import { saveSettings } from '../state/settings';
import { t } from '../i18n';

export function SettingsConnection() {
  const [autoReconnect, setAutoReconnect] = useSetting('autoReconnect');
  const [restoreLayout, setRestoreLayout] = useSetting('restoreLayout');
  const [monitorSec] = useSetting('monitorIntervalSec');
  const [mlogMax] = useSetting('mergedLogMaxLines');

  return (
    <Group>
      <ToggleRow
        title={t('conn.autoReconnect')}
        desc={t('conn.autoReconnectDesc')}
        checked={autoReconnect}
        onChange={setAutoReconnect}
      />
      <ToggleRow
        title={t('conn.restoreLayout')}
        desc={t('conn.restoreLayoutDesc')}
        checked={restoreLayout}
        onChange={setRestoreLayout}
      />
      {/* 서버 모니터링 주기 (ui/settings.md §4, D183) */}
      <Field label={t('mon.intervalLabel')} help={t('mon.intervalHelp')}>
        <NumberField
          label={t('mon.intervalLabel')}
          value={Number(monitorSec) || 5}
          min={1}
          max={60}
          fallback={5}
          onCommit={(v) => void saveSettings({ monitorIntervalSec: v })}
        />
      </Field>
      {/* 통합 로그 보관 줄 수 (ui/merged-log.md §1, D188) */}
      <Field label={t('mlog.maxLinesLabel')} help={t('mlog.maxLinesHelp')}>
        <NumberField
          label={t('mlog.maxLinesLabel')}
          value={Number(mlogMax) || 200000}
          min={50000}
          max={1000000}
          fallback={200000}
          onCommit={(v) => void saveSettings({ mergedLogMaxLines: v })}
        />
      </Field>
    </Group>
  );
}
