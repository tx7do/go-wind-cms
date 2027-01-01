import type { ComputedRef } from 'vue'
import type { SupportedLanguagesType } from '@/core/preferences/types'

export interface LocaleOption {
  key: SupportedLanguagesType
  label: string
}

/**
 * 语言切换选项（code + 展示名），数据源是 nuxt.config.ts 的 i18n.locales（单一事实源）：
 * 新增语言只需在 nuxt.config 登记并补一份 locales/<code>/ 目录，各处菜单自动出现。
 */
export function useLocaleOptions(): ComputedRef<LocaleOption[]> {
  const { locales } = useI18n()
  return computed<LocaleOption[]>(() =>
    (locales.value as Array<{ code: string; name?: string }>).map((item) => ({
      key: item.code as SupportedLanguagesType,
      label: item.name || item.code,
    })),
  )
}
