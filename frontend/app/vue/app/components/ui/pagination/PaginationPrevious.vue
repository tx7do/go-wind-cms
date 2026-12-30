<script setup lang="ts">
import { type HTMLAttributes } from 'vue'
import { XIcon } from '@/plugins/xicon'
import { cn } from '@/lib/utils'
import UiPaginationLink from './PaginationLink.vue'

const { t } = useI18n()
const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <UiPaginationLink
    :aria-label="t('ui.pagination.go_to_previous_page')"
    size="default"
    :class="cn('gap-1 px-2.5', props.class)"
    v-bind="$attrs"
  >
    <XIcon icon="lucide:chevron-left" :size="16" />
    <span>{{ t('ui.pagination.previous') }}</span>
  </UiPaginationLink>
</template>
