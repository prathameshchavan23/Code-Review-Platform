<template>
  <div class="max-w-7xl mx-auto px-6 py-8" v-if="review">
    <!-- Header -->
    <div class="flex items-start justify-between mb-6 animate-fade-in">
      <div>
        <div class="flex items-center gap-3 mb-2">
          <router-link to="/" class="text-[var(--text-secondary)] hover:text-[var(--text)] transition-colors">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
            </svg>
          </router-link>
          <h1 class="text-2xl font-bold">{{ getField(review, 'title', 'Title') }}</h1>
          <span :class="['badge', `badge-${getField(review, 'status', 'Status')}`]">
            {{ formatStatus(getField(review, 'status', 'Status')) }}
          </span>
        </div>
        <p class="text-[var(--text-secondary)] text-sm">
          by <strong>{{ getField(review, 'author_name', 'AuthorName') }}</strong> · {{ getField(review, 'language', 'Language') }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button v-if="getField(review, 'status', 'Status') !== 'approved'" @click="handleStatusChange('approved')" class="btn btn-success text-sm py-2">
          ✓ Approve
        </button>
        <button v-if="getField(review, 'status', 'Status') !== 'changes_requested'" @click="handleStatusChange('changes_requested')" class="btn btn-danger text-sm py-2">
          ✗ Request Changes
        </button>
      </div>
    </div>

    <!-- Description -->
    <div v-if="getField(review, 'description', 'Description')" class="glass p-4 mb-6 animate-fade-in">
      <p class="text-sm text-[var(--text-secondary)]">{{ getField(review, 'description', 'Description') }}</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Code Area -->
      <div class="lg:col-span-2">
        <div class="glass overflow-hidden animate-fade-in">
          <div class="px-4 py-3 border-b border-[var(--border)] flex items-center justify-between">
            <span class="text-sm font-medium">Code</span>
            <span class="px-2 py-1 rounded bg-[var(--surface)] text-xs code-font">{{ getField(review, 'language', 'Language') }}</span>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm code-font">
              <tbody>
                <tr v-for="(line, idx) in codeLines" :key="idx"
                  class="hover:bg-[var(--surface-lighter)]/30 group cursor-pointer"
                  :class="{ 'bg-yellow-500/5': hasCommentOnLine(Number(idx) + 1), 'bg-red-500/5': hasAnalysisOnLine(Number(idx) + 1) }"
                  @click="selectLine(Number(idx) + 1)"
                >
                  <td class="px-3 py-0 text-right text-[var(--text-secondary)] select-none w-12 border-r border-[var(--border)]"
                    style="line-height: 22px;">
                    {{ Number(idx) + 1 }}
                  </td>
                  <td class="relative">
                    <span v-if="hasAnalysisOnLine(Number(idx) + 1)"
                      class="absolute left-1 top-1/2 -translate-y-1/2 w-2 h-2 rounded-full"
                      :class="getAnalysisSeverityColor(Number(idx) + 1)"
                      :title="getAnalysisMessage(Number(idx) + 1)"
                    ></span>
                    <pre class="px-4 py-0 whitespace-pre" style="line-height: 22px;">{{ line }}</pre>
                  </td>
                  <td class="w-8 px-1">
                    <button
                      class="opacity-0 group-hover:opacity-100 transition-opacity text-indigo-400 hover:text-indigo-300"
                      @click.stop="selectLine(Number(idx) + 1)"
                      title="Add comment"
                    >
                      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                      </svg>
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Comments & Analysis Sidebar -->
      <div class="space-y-6">
        <!-- Add Comment -->
        <div v-if="selectedLine" class="glass p-4 animate-slide-in">
          <div class="flex items-center justify-between mb-3">
            <h3 class="text-sm font-semibold">Comment on line {{ selectedLine }}</h3>
            <button @click="selectedLine = null" class="text-[var(--text-secondary)] hover:text-[var(--text)]">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <textarea v-model="newComment" class="input text-sm" rows="3" placeholder="Write your comment..."></textarea>
          <button @click="submitComment" :disabled="!newComment.trim()" class="btn btn-primary text-sm mt-3 w-full justify-center">
            Add Comment
          </button>
        </div>

        <!-- Comments List -->
        <div class="glass p-4 animate-fade-in">
          <h3 class="text-sm font-semibold mb-4 flex items-center gap-2">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" />
            </svg>
            Comments ({{ reviewStore.comments.length }})
          </h3>
          <div v-if="reviewStore.comments.length === 0" class="text-sm text-[var(--text-secondary)] py-4 text-center">
            No comments yet. Click a line to add one.
          </div>
          <div v-else class="space-y-3 max-h-96 overflow-y-auto">
            <div v-for="comment in reviewStore.comments" :key="getField(comment, 'id', 'Id')"
              class="p-3 rounded-lg bg-[var(--surface)] text-sm animate-fade-in">
              <div class="flex items-center justify-between mb-2">
                <div class="flex items-center gap-2">
                  <div class="w-5 h-5 rounded-full bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white text-[10px] font-bold">
                    {{ (getField(comment, 'author_name', 'AuthorName') || '?')[0].toUpperCase() }}
                  </div>
                  <span class="font-medium text-xs">{{ getField(comment, 'author_name', 'AuthorName') }}</span>
                </div>
                <span class="text-xs text-[var(--text-secondary)] code-font">Line {{ getField(comment, 'line_number', 'LineNumber') }}</span>
              </div>
              <p class="text-[var(--text-secondary)]">{{ getField(comment, 'content', 'Content') }}</p>
            </div>
          </div>
        </div>

        <!-- Analysis Results -->
        <div class="glass p-4 animate-fade-in">
          <h3 class="text-sm font-semibold mb-4 flex items-center gap-2">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            Analysis Results
          </h3>
          <div v-if="analysisResults.length === 0" class="text-sm text-[var(--text-secondary)] py-4 text-center">
            <div class="w-6 h-6 border-2 border-indigo-500 border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
            Analysis in progress...
          </div>
          <div v-else class="space-y-2 max-h-64 overflow-y-auto">
            <div v-for="result in analysisResults" :key="result.id"
              class="p-2 rounded-lg text-xs border"
              :class="{
                'bg-red-500/10 border-red-500/30': result.severity === 'error',
                'bg-amber-500/10 border-amber-500/30': result.severity === 'warning',
                'bg-blue-500/10 border-blue-500/30': result.severity === 'info',
              }"
            >
              <div class="flex items-center gap-2 mb-1">
                <span class="font-semibold uppercase"
                  :class="{
                    'text-red-400': result.severity === 'error',
                    'text-amber-400': result.severity === 'warning',
                    'text-blue-400': result.severity === 'info',
                  }"
                >{{ result.severity }}</span>
                <span class="text-[var(--text-secondary)] code-font">Line {{ result.line_number }}</span>
              </div>
              <p class="text-[var(--text-secondary)]">{{ result.message }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- Loading state -->
  <div v-else class="flex items-center justify-center min-h-[60vh]">
    <div class="w-8 h-8 border-2 border-indigo-500 border-t-transparent rounded-full animate-spin"></div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, inject, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useReviewStore } from '../stores/review'
import { useWebSocket } from '../composables/useWebSocket'

const route = useRoute()
const reviewStore = useReviewStore()
const showToast = inject<(msg: string, type: string) => void>('showToast')
const { messages } = useWebSocket()

const review = computed(() => reviewStore.currentReview)
const selectedLine = ref<number | null>(null)
const newComment = ref('')
const analysisResults = ref<any[]>([])

// Helper to safely get a field from object that may use snake_case or PascalCase
function getField(obj: any, snakeKey: string, pascalKey: string): any {
  if (!obj) return ''
  return obj[snakeKey] !== undefined ? obj[snakeKey] : obj[pascalKey]
}

const codeLines = computed(() => {
  const content = getField(review.value, 'code_content', 'CodeContent') || ''
  return content.split('\n')
})

function formatStatus(s: string): string {
  return s?.replace(/_/g, ' ') || ''
}

function hasCommentOnLine(line: number): boolean {
  return reviewStore.comments.some(c => getField(c, 'line_number', 'LineNumber') === line)
}

function hasAnalysisOnLine(line: number): boolean {
  return analysisResults.value.some(a => a.line_number === line)
}

function getAnalysisSeverityColor(line: number): string {
  const result = analysisResults.value.find(a => a.line_number === line)
  if (!result) return ''
  const colors: Record<string, string> = {
    error: 'bg-red-500',
    warning: 'bg-amber-500',
    info: 'bg-blue-500',
  }
  return colors[result.severity] || 'bg-blue-500'
}

function getAnalysisMessage(line: number): string {
  const result = analysisResults.value.find(a => a.line_number === line)
  return result?.message || ''
}

function selectLine(line: number) {
  selectedLine.value = selectedLine.value === line ? null : line
}

async function submitComment() {
  if (!selectedLine.value || !newComment.value.trim()) return
  const reviewId = route.params.id as string
  try {
    await reviewStore.addComment(reviewId, selectedLine.value, newComment.value)
    newComment.value = ''
    selectedLine.value = null
    showToast?.('Comment added', 'success')
  } catch {
    showToast?.('Failed to add comment', 'error')
  }
}

async function handleStatusChange(status: string) {
  const reviewId = route.params.id as string
  try {
    await reviewStore.updateStatus(reviewId, status)
    showToast?.(`Review ${status.replace(/_/g, ' ')}`, 'success')
  } catch {
    showToast?.('Failed to update status', 'error')
  }
}

// Watch for real-time updates
watch(messages, (msgs) => {
  if (msgs.length > 0) {
    const latest = msgs[msgs.length - 1]
    if (latest.type === 'comment_added') {
      const reviewId = route.params.id as string
      reviewStore.fetchComments(reviewId)
    }
  }
})

onMounted(async () => {
  const reviewId = route.params.id as string
  await Promise.all([
    reviewStore.fetchReview(reviewId),
    reviewStore.fetchComments(reviewId),
  ])
})
</script>
