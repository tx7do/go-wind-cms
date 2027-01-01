<script setup lang="ts">
import { XIcon } from '@/plugins/xicon'
import { usePreferences } from '@/core/preferences/use-preferences'
import type { SupportedLanguagesType } from '@/core/preferences/types'

const { isDark, toggleTheme } = usePreferences()
const { locale, t } = useI18n()
const switchLocalePath = useSwitchLocalePath()

// 语言选项（来自 nuxt.config 的 i18n.locales，单一事实源）
const languageOptions = useLocaleOptions()

const handleSelectLanguage = (key: string) => {
  navigateTo(switchLocalePath(key as SupportedLanguagesType))
}
</script>

<template>
  <div class="fixed top-4 right-4 z-100 flex gap-2 rounded-xl border border-border bg-card/90 p-1.5 backdrop-blur-md shadow-md transition-all duration-300 hover:shadow-lg max-md:top-3 max-md:right-3 max-md:p-1 max-md:gap-1">
    <select
      class="rounded-lg border border-border bg-background px-3 py-2 text-sm font-medium text-foreground cursor-pointer outline-none transition-all duration-300 hover:border-primary hover:bg-card max-md:px-2 max-md:py-1.5 max-md:text-xs"
      :value="locale"
      @change="handleSelectLanguage(($event.target as HTMLSelectElement).value)"
    >
      <option v-for="opt in languageOptions" :key="opt.key" :value="opt.key">
        {{ opt.label }}
      </option>
    </select>
    <button
      class="flex min-w-9 h-9 items-center justify-center gap-1.5 rounded-lg bg-background border border-border text-foreground cursor-pointer transition-all duration-300 hover:-translate-y-0.5 hover:shadow-md hover:border-primary hover:bg-card max-md:min-w-8 max-md:h-8 max-md:text-sm"
      @click="toggleTheme"
      :aria-label="t('navbar.aria.toggle_theme')"
    >
      <XIcon :icon="isDark ? 'carbon:sun' : 'carbon:moon'" :size="18" class="theme-icon-animate" />
    </button>
  </div>
</template>
