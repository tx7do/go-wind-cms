<script setup lang="ts">
import { XIcon } from '@/plugins/xicon'
import { cn } from '@/lib/utils'
import { fetchListComment, createComment } from '@/api/composables/comment'

const props = defineProps<{
  objectId: string | null
  contentType: string | null
}>()

const { t } = useI18n()

const submitting = ref(false)
const loading = ref(false)
const comments = ref<any[]>([])

const currentPage = ref(1)
const pageSize = 20
const total = ref(0)
const hasMore = ref(true)
const loadingMore = ref(false)

const newComment = reactive({
  content: '',
  authorName: '',
  authorEmail: '',
})

const commentsListRef = ref<HTMLElement | null>(null)

const hasComments = computed(() => comments.value.length > 0)
const showLoadMore = computed(() => hasMore.value && !loadingMore.value)

async function loadComments(reset = false) {
  if (!props.objectId || !props.contentType) return
  if (loading.value || (loadingMore.value && !reset)) return

  if (reset) {
    loading.value = true
  } else {
    loadingMore.value = true
  }

  try {
    const res = await fetchListComment({
      paging: { page: reset ? 1 : currentPage.value, pageSize },
      formValues: {
        objectId: props.objectId,
        contentType: props.contentType,
        status: 'STATUS_APPROVED',
      },
    })
    const newComments = res?.items || []
    // total 为 uint64，proto3 JSON 下是字符串，转回 number 参与分页比较
    const newTotal = Number(res?.total || 0)

    if (reset) {
      comments.value = newComments
    } else {
      comments.value = [...comments.value, ...newComments]
    }

    total.value = newTotal
    hasMore.value = comments.value.length < newTotal
    currentPage.value++
  } catch (error) {
    console.error('Load comments failed:', error)
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

function loadMoreComments() {
  if (hasMore.value && !loadingMore.value) {
    loadComments()
  }
}

async function handleSubmitComment() {
  // 使用 DOMParser 提取纯文本，避免 detached div innerHTML 触发 onerror
  const doc = new DOMParser().parseFromString(newComment.content, 'text/html')
  const textContent = doc.body.textContent?.trim() || ''
  if (!textContent) {
    alert(t('comment.empty_content'))
    return
  }
  if (!newComment.authorName.trim()) {
    alert(t('comment.invalid_nickname'))
    return
  }
  if (!newComment.authorEmail.trim()) {
    alert(t('comment.invalid_email'))
    return
  }
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(newComment.authorEmail)) {
    alert(t('comment.invalid_email'))
    return
  }
  if (!props.objectId || submitting.value) return

  submitting.value = true
  try {
    await createComment({
      objectId: props.objectId,
      contentType: props.contentType ?? undefined,
      content: newComment.content,
      authorName: newComment.authorName,
      authorEmail: newComment.authorEmail,
      status: 'STATUS_PENDING',
    })
    alert(t('comment.comment_submitted'))
    newComment.content = ''
    newComment.authorName = ''
    newComment.authorEmail = ''
    currentPage.value = 1
    await loadComments(true)
    setTimeout(() => {
      commentsListRef.value?.scrollIntoView({ behavior: 'smooth' })
    }, 100)
  } catch (error) {
    console.error('Submit comment failed:', error)
    alert(error?.message || t('comment.submit_comment_failed'))
  } finally {
    submitting.value = false
  }
}

async function handleReply(comment: any, content: string, authorName: string, authorEmail: string) {
  if (!content.trim()) {
    alert(t('comment.empty_content'))
    return
  }
  if (!authorName.trim()) {
    alert(t('comment.invalid_nickname'))
    return
  }
  if (!authorEmail.trim()) {
    alert(t('comment.invalid_email'))
    return
  }
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(authorEmail)) {
    alert(t('comment.invalid_email'))
    return
  }
  if (!props.objectId || submitting.value) return

  submitting.value = true
  try {
    await createComment({
      objectId: props.objectId,
      contentType: props.contentType ?? undefined,
      content: content.trim(),
      authorName: authorName,
      authorEmail: authorEmail,
      parentId: comment.id,
      replyToId: comment.id,
      status: 'STATUS_PENDING',
    })
    alert(t('comment.comment_posted'))
    currentPage.value = 1
    await loadComments(true)
  } catch (error) {
    console.error('Submit reply failed:', error)
    alert(error?.message || t('comment.submit_comment_failed'))
  } finally {
    submitting.value = false
  }
}

async function loadChildren(parentComment: any) {
  if (!props.objectId || !props.contentType) return
  try {
    const res = await fetchListComment({
      paging: { page: 1, pageSize: 50 },
      formValues: {
        objectId: props.objectId,
        contentType: props.contentType,
        parentId: parentComment.id,
        status: 'STATUS_APPROVED',
      },
    })
    parentComment.children = res?.items || []
  } catch (error) {
    console.error('Load children failed:', error)
    throw error
  }
}

onMounted(() => {
  if (props.objectId && props.contentType) {
    loadComments(true)
  }
})
</script>

<template>
  <section :class="cn(
    'mb-10 rounded-2xl border border-border bg-card p-6 shadow-sm backdrop-blur-sm md:p-8',
    'max-md:rounded-xl',
  )">
    <!-- Section Header -->
    <div class="mb-8">
      <h2 class="flex items-center gap-2.5 text-2xl font-bold tracking-tight text-foreground max-md:text-xl">
        <XIcon icon="carbon:chat" :size="24" />
        {{ t('comment.comments_count', { count: comments.length }) }}
      </h2>
    </div>

    <!-- Comment Form -->
    <div :class="cn(
      'relative mb-8 overflow-hidden rounded-2xl border border-primary/10 p-5 md:p-6',
      'bg-linear-to-br from-card to-primary/2 shadow-sm',
      'transition-all duration-400 hover:border-primary hover:shadow-md',
      'max-md:rounded-xl',
    )">
      <div class="absolute top-0 left-0 right-0 h-1 bg-primary opacity-90" />

      <div class="mb-5 flex items-center gap-2.5">
        <XIcon icon="carbon:edit" :size="22" class="text-primary" />
        <h3 class="text-lg font-bold tracking-tight text-foreground max-md:text-base">
          {{ t('comment.write_comment') }}
        </h3>
      </div>

      <div class="flex flex-col gap-4">
        <div class="grid grid-cols-2 gap-4 max-md:grid-cols-1 max-md:gap-3">
          <input
            v-model="newComment.authorName"
            :placeholder="t('comment.nickname') + ' *'"
            :class="cn(
              'w-full rounded-lg border border-border bg-background px-4 py-3 text-foreground',
              'transition-all duration-300 hover:border-primary',
              'focus:border-primary focus:outline-none focus:ring-[3px] focus:ring-primary/15',
              'disabled:cursor-not-allowed disabled:opacity-60',
            )"
            :disabled="submitting"
          />
          <input
            v-model="newComment.authorEmail"
            type="email"
            :placeholder="t('comment.email') + ' *'"
            :class="cn(
              'w-full rounded-lg border border-border bg-background px-4 py-3 text-foreground',
              'transition-all duration-300 hover:border-primary',
              'focus:border-primary focus:outline-none focus:ring-[3px] focus:ring-primary/15',
              'disabled:cursor-not-allowed disabled:opacity-60',
            )"
            :disabled="submitting"
          />
        </div>
        <div class="flex flex-col gap-2">
          <CommentRichTextEditor
            v-model="newComment.content"
            :submitting="submitting"
            :placeholder="t('comment.write_comment')"
            :max-length="1000"
            :submit-label="t('comment.submit_comment')"
            @submit="handleSubmitComment"
          />
        </div>
        <div class="flex flex-wrap items-center gap-4 max-md:flex-col max-md:items-stretch">
          <span class="flex items-center gap-2 rounded-lg border border-primary/10 bg-primary/5 px-3.5 py-2 text-[13px] text-muted-foreground max-md:justify-center max-md:text-xs max-md:px-3 max-md:py-1.5">
            <XIcon icon="carbon:information" :size="16" class="text-primary" />
            {{ t('comment.fill_form_info') }}
          </span>
        </div>
      </div>
    </div>

    <!-- Comments List -->
    <div v-if="hasComments" ref="commentsListRef" class="flex flex-col gap-7">
      <CommentTree
        :comments="comments"
        :on-reply="handleReply"
        :on-load-children="loadChildren"
      />

      <div v-if="showLoadMore" class="mt-8 flex justify-center border-t border-primary/8 pt-6">
        <UiButton size="lg" :disabled="loadingMore" @click="loadMoreComments">
          {{ loadingMore ? 'Loading...' : t('comment.load_more') }}
        </UiButton>
      </div>

      <div v-if="!hasMore && hasComments" class="py-5 text-center text-sm font-medium tracking-wide text-muted-foreground">
        {{ t('comment.no_more') }}
      </div>
    </div>

    <UiAppEmpty v-else-if="!loading" :description="t('comment.no_comments')" in-container />
  </section>
</template>
