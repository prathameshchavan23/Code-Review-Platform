<template>
  <div class="max-w-4xl mx-auto px-6 py-8">
    <div class="glass p-8 animate-fade-in">
      <h1 class="text-2xl font-bold mb-6">Submit Code Review</h1>

      <form @submit.prevent="handleSubmit" class="space-y-6">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Title</label>
            <input v-model="form.title" type="text" class="input" placeholder="Fix: null pointer in auth module" required />
          </div>
          <div>
            <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Language</label>
            <select v-model="form.language" class="input" required>
              <option value="" disabled>Select language</option>
              <option value="javascript">JavaScript</option>
              <option value="typescript">TypeScript</option>
              <option value="python">Python</option>
              <option value="go">Go</option>
              <option value="java">Java</option>
              <option value="rust">Rust</option>
              <option value="c">C</option>
              <option value="cpp">C++</option>
              <option value="ruby">Ruby</option>
              <option value="php">PHP</option>
              <option value="other">Other</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Description</label>
          <textarea v-model="form.description" class="input" rows="3"
            placeholder="Brief description of the changes and what reviewers should focus on..."></textarea>
        </div>

        <div>
          <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Code</label>
          <div class="relative">
            <div class="absolute top-3 left-3 text-[var(--text-secondary)] text-xs select-none">
              <div v-for="n in lineCount" :key="n" class="h-[20px] code-font text-right pr-3 leading-[20px]">{{ n }}</div>
            </div>
            <textarea
              v-model="form.code_content"
              class="input code-font text-sm pl-14 pr-4 py-3"
              :rows="Math.max(15, lineCount + 2)"
              placeholder="Paste your code here..."
              spellcheck="false"
              required
              style="line-height: 20px; resize: vertical; tab-size: 2;"
              @keydown.tab.prevent="insertTab"
            ></textarea>
          </div>
        </div>

        <div class="flex items-center justify-end gap-3">
          <router-link to="/" class="btn btn-secondary">Cancel</router-link>
          <button type="submit" :disabled="loading" class="btn btn-primary">
            <svg v-if="loading" class="w-4 h-4 animate-spin" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
            </svg>
            {{ loading ? 'Submitting...' : 'Submit for Review' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, inject } from 'vue'
import { useRouter } from 'vue-router'
import { useReviewStore } from '../stores/review'

const reviewStore = useReviewStore()
const router = useRouter()
const showToast = inject<(msg: string, type: string) => void>('showToast')

const form = ref({
  title: '',
  description: '',
  code_content: '',
  language: '',
})
const loading = ref(false)

const lineCount = computed(() => {
  return (form.value.code_content || '').split('\n').length
})

function insertTab(e: KeyboardEvent) {
  const target = e.target as HTMLTextAreaElement
  const start = target.selectionStart
  const end = target.selectionEnd
  form.value.code_content = form.value.code_content.substring(0, start) + '  ' + form.value.code_content.substring(end)
  setTimeout(() => {
    target.selectionStart = target.selectionEnd = start + 2
  }, 0)
}

async function handleSubmit() {
  loading.value = true
  try {
    const created = await reviewStore.createReview(form.value)
    showToast?.('Review submitted successfully!', 'success')
    router.push(`/reviews/${created.Id || created.id}`)
  } catch (e: any) {
    showToast?.(e.response?.data?.error || 'Failed to submit review', 'error')
  } finally {
    loading.value = false
  }
}
</script>
