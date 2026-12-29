/**
 * 任务模块枚举映射常量
 */

type TFn = (key: string, options?: Record<string, unknown>) => string;

// ========== 任务类型 ==========

export const TASK_TYPE_COLORS: Record<string, string> = {
  PERIODIC: 'blue',
  DELAY: 'orange',
  WAIT_RESULT: 'green',
};

export function getTaskTypeMap(t: TFn) {
  return {
    PERIODIC: { text: t('taskType.PERIODIC'), color: TASK_TYPE_COLORS.PERIODIC },
    DELAY: { text: t('taskType.DELAY'), color: TASK_TYPE_COLORS.DELAY },
    WAIT_RESULT: { text: t('taskType.WAIT_RESULT'), color: TASK_TYPE_COLORS.WAIT_RESULT },
  };
}

export function getTaskTypeOptions(t: TFn) {
  return [
    { label: t('taskType.PERIODIC'), value: 'PERIODIC' },
    { label: t('taskType.DELAY'), value: 'DELAY' },
    { label: t('taskType.WAIT_RESULT'), value: 'WAIT_RESULT' },
  ];
}

// ========== 启用状态选项 ==========

export function getEnableOptions(t: TFn) {
  return [
    { label: t('enableMap.true'), value: 'true' },
    { label: t('enableMap.false'), value: 'false' },
  ];
}

// ========== Cron 轻量格式化 ==========

/** 轻量解析常见 5 段式 Cron 表达式为可读说明；解析不了返回 null（只显示原文） */
export function describeCronSpec(spec?: string | null, t?: TFn): string | null {
  if (!spec) return null;
  const parts = spec.trim().split(/\s+/);
  if (parts.length !== 5) return null;
  const [min, hour, dom, mon, dow] = parts;
  const tr = (key: string, opts?: Record<string, unknown>): string =>
    t ? t(key, opts) : key;

  if (mon !== '*') return null;

  // 每分钟 / 每 N 分钟
  if (hour === '*' && dom === '*' && dow === '*') {
    if (min === '*') return tr('cronDesc.everyMinute');
    const stepMin = min.match(/^\*\/(\d+)$/);
    if (stepMin) return tr('cronDesc.everyNMinutes', { n: stepMin[1] });
    if (/^\d+$/.test(min)) return tr('cronDesc.hourlyAtMin', { min: min.padStart(2, '0') });
    return null;
  }

  // 每 N 小时
  if (dom === '*' && dow === '*' && /^\d+$/.test(min)) {
    const stepHour = hour.match(/^\*\/(\d+)$/);
    if (stepHour) {
      return min === '0'
        ? tr('cronDesc.everyNHours', { n: stepHour[1] })
        : tr('cronDesc.everyNHoursAtMin', { n: stepHour[1], min: min.padStart(2, '0') });
    }
    if (/^\d+$/.test(hour)) {
      return tr('cronDesc.dailyAt', { time: `${hour.padStart(2, '0')}:${min.padStart(2, '0')}` });
    }
  }

  // 每周某天 HH:mm
  if (dom === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && /^[0-7]$/.test(dow)) {
    return tr('cronDesc.weeklyAt', {
      dow: tr(`cronDow.${dow}`),
      time: `${hour.padStart(2, '0')}:${min.padStart(2, '0')}`,
    });
  }

  // 每月某日 HH:mm
  if (dow === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && /^\d+$/.test(dom)) {
    return tr('cronDesc.monthlyAt', {
      dom,
      time: `${hour.padStart(2, '0')}:${min.padStart(2, '0')}`,
    });
  }

  return null;
}
