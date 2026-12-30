<script setup lang="ts">
import { computed, ref } from 'vue'
import { RotateCcw, Monitor, Sun, Moon } from 'lucide-vue-next'
import {
  COLOR_PRESETS,
  preferencesManager,
  updatePreferences,
} from '@/core/preferences'
import { usePreferences } from '@/core/preferences/use-preferences'
import type { Preferences, ThemeModeType } from '@/core/preferences/types'

import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()

const isOpen = computed({
  get: () => props.open,
  set: (val) => emit('update:open', val),
})

const { t } = useI18n()
const { locale } = usePreferences()
const preferences = preferencesManager.getPreferences()

// 主题模式选项
const themeModes = computed<{ label: string; value: ThemeModeType; icon: typeof Monitor }[]>(() => [
  { label: t('preferences.mode.auto'), value: 'auto', icon: Monitor },
  { label: t('preferences.mode.light'), value: 'light', icon: Sun },
  { label: t('preferences.mode.dark'), value: 'dark', icon: Moon },
])

// 语言选项
const locales = [
  { label: '中文', value: 'zh-CN' },
  { label: 'English', value: 'en-US' },
  { label: 'العربية', value: 'ar' },
]

// 页面切换动画选项
const transitionOptions = computed(() => [
  { label: t('preferences.transition.fade'), value: 'fade' },
  { label: t('preferences.transition.fade_down'), value: 'fade-down' },
  { label: t('preferences.transition.fade_slide'), value: 'fade-slide' },
  { label: t('preferences.transition.fade_up'), value: 'fade-up' },
])

// 响应式状态
const currentMode = ref<ThemeModeType>(preferences.theme.mode)
const selectedColorIdx = ref(
  COLOR_PRESETS.findIndex((p) => p.type === preferences.theme.builtinType),
)
const currentTransition = ref(preferences.transition.name)

function applyThemeMode(mode: ThemeModeType) {
  currentMode.value = mode
  updatePreferences({ theme: { mode } })
}

function applyColorPreset(idx: number) {
  selectedColorIdx.value = idx
  const preset = COLOR_PRESETS[idx]
  if (preset) {
    updatePreferences({
      theme: {
        builtinType: preset.type,
        colorPrimary: preset.color,
      },
    })
  }
}

function applyLocale(value: string) {
  updatePreferences({ app: { locale: value as Preferences['app']['locale'] } })
}

function applyTransition(name: string) {
  currentTransition.value = name
  updatePreferences({ transition: { name } })
}

function handleReset() {
  preferencesManager.resetPreferences()
  const prefs = preferencesManager.getPreferences()
  currentMode.value = prefs.theme.mode
  currentTransition.value = prefs.transition.name
  selectedColorIdx.value = COLOR_PRESETS.findIndex(
    (p) => p.type === prefs.theme.builtinType,
  )
}
</script>

<template>
  <Sheet v-model:open="isOpen">
    <SheetContent side="right" class="w-full sm:max-w-md overflow-y-auto">
      <SheetHeader>
        <SheetTitle>{{ t('preferences.title') }}</SheetTitle>
        <SheetDescription>{{ t('preferences.description') }}</SheetDescription>
      </SheetHeader>

      <div class="mt-6 space-y-8">
        <!-- 主题模式 -->
        <div class="space-y-2">
          <Label>{{ t('preferences.theme.label') }}</Label>
          <div class="grid grid-cols-3 gap-3">
            <button
              v-for="item in themeModes"
              :key="item.value"
              class="flex flex-col items-center gap-2 rounded-lg border-2 p-4 transition-colors hover:bg-accent"
              :class="
                currentMode === item.value
                  ? 'border-primary bg-primary/10'
                  : 'border-border'
              "
              @click="applyThemeMode(item.value)"
            >
              <component :is="item.icon" class="size-5" />
              <span class="text-xs">{{ item.label }}</span>
            </button>
          </div>
        </div>

        <!-- 主题色 -->
        <div class="space-y-2">
          <Label>{{ t('preferences.color') }}</Label>
          <div class="flex flex-wrap gap-3">
            <button
              v-for="(preset, idx) in COLOR_PRESETS"
              :key="preset.type"
              class="size-8 rounded-full border-2 transition-transform hover:scale-110"
              :class="
                selectedColorIdx === idx
                  ? 'border-primary ring-2 ring-primary/30'
                  : 'border-border'
              "
              :style="
                preset.color
                  ? { backgroundColor: preset.color }
                  : {
                      background:
                        'conic-gradient(red, orange, yellow, green, blue, indigo, violet, red)',
                    }
              "
              :title="preset.type"
              @click="applyColorPreset(idx)"
            />
          </div>
        </div>

        <!-- 语言 -->
        <div class="space-y-2">
          <Label>{{ t('preferences.language') }}</Label>
          <div class="grid grid-cols-2 gap-3">
            <button
              v-for="item in locales"
              :key="item.value"
              class="rounded-lg border-2 px-4 py-2 text-sm transition-colors hover:bg-accent"
              :class="
                locale === item.value
                  ? 'border-primary bg-primary/10'
                  : 'border-border'
              "
              @click="applyLocale(item.value)"
            >
              {{ item.label }}
            </button>
          </div>
        </div>

        <!-- 页面切换动画 -->
        <div class="space-y-2">
          <Label>{{ t('preferences.transition.label') }}</Label>
          <Select
            :model-value="currentTransition"
            @update:model-value="applyTransition"
          >
            <SelectTrigger>
              <SelectValue :placeholder="t('preferences.transition.placeholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="item in transitionOptions"
                :key="item.value"
                :value="item.value"
              >
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- 重置按钮 -->
        <div class="pt-4">
          <Button
            variant="outline"
            class="w-full"
            @click="handleReset"
          >
            <RotateCcw class="size-4" />
            {{ t('preferences.reset') }}
          </Button>
        </div>
      </div>
    </SheetContent>
  </Sheet>
</template>
