<template>
  <div class="max-w-7xl mx-auto px-6 py-8">
    <!-- Stats Section -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-8 animate-fade-in">
      <div class="glass p-5 glow-hover transition-all cursor-default">
        <div class="text-[var(--text-secondary)] text-sm font-medium mb-1">Total Reviews</div>
        <div class="text-3xl font-bold">{{ reviewStore.totalReviews }}</div>
      </div>
      <div class="glass p-5 glow-hover transition-all cursor-default">
        <div class="text-[var(--text-secondary)] text-sm font-medium mb-1">Pending</div>
        <div class="text-3xl font-bold text-amber-400">{{ pendingCount }}</div>
      </div>
      <div class="glass p-5 glow-hover transition-all cursor-default">
        <div class="text-[var(--text-secondary)] text-sm font-medium mb-1">Approved</div>
        <div class="text-3xl font-bold text-emerald-400">{{ approvedCount }}</div>
      </div>
      <div class="glass p-5 glow-hover transition-all cursor-default">
        <div class="text-[var(--text-secondary)] text-sm font-medium mb-1">Needs Changes</div>
        <div class="text-3xl font-bold text-red-400">{{ changesCount }}</div>
      </div>
    </div>

    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold">Code Reviews</h1>
      <div class="flex items-center gap-3">
        <!-- Status Filter -->
        <select v-model="statusFilter" @change="loadReviews" class="input w-48 py-2">
          <option value="">All Status</option>
          <option value="pending">Pending</option>
          <option value="in_review">In Review</option>
          <option value="approved">Approved</option>
          <option value="changes_requested">Changes Requested</option>
        </select>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="reviewStore.loading" class="flex items-center justify-center py-20">
      <div class="w-8 h-8 border-2 border-indigo-500 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <!-- Empty state -->
    <div v-else-if="reviewStore.reviews.length === 0" class="glass p-16 text-center animate-fade-in">
      <svg class="w-16 h-16 mx-auto text-[var(--text-secondary)] mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />
      </svg>
      <h3 class="text-lg font-semibold mb-2">No reviews yet</h3>
      <p class="text-[var(--text-secondary)] mb-6">Submit your first code review to get started</p>
      <router-link to="/reviews/new" class="btn btn-primary">
        Create First Review
      </router-link>
    </div>

    <!-- Reviews Grid -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <router-link
        v-for="review in reviewStore.reviews"
        :key="review.id"
        :to="`/reviews/${review.id}`"
        class="glass p-5 glow-hover transition-all animate-fade-in block"
      >
        <div class="flex items-start justify-between mb-3">
          <h3 class="font-semibold text-base truncate pr-3">{{ review.title }}</h3>
          <span :class="['badge', `badge-${review.status}`]">
            {{ formatStatus(review.status) }}
          </span>
        </div>
        <p class="text-sm text-[var(--text-secondary)] mb-4 line-clamp-2">
          {{ review.description || 'No description' }}
        </p>
        <div class="flex items-center justify-between text-xs text-[var(--text-secondary)]">
          <div class="flex items-center gap-2">
            <div class="w-5 h-5 rounded-full bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white text-[10px] font-bold">
              {{ review.author_name?.[0]?.toUpperCase() || '?' }}
            </div>
            <span>{{ review.author_name }}</span>
          </div>
          <div class="flex items-center gap-3">
            <span class="flex items-center gap-1">
              <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" />
              </svg>
              {{ review.comment_count || 0 }}
            </span>
            <span class="px-2 py-0.5 rounded bg-[var(--surface)] code-font">{{ review.language }}</span>
          </div>
        </div>
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useReviewStore } from '../stores/review'

const reviewStore = useReviewStore()
const statusFilter = ref('')

const pendingCount = computed(() => reviewStore.reviews.filter(r => r.status === 'pending').length)
const approvedCount = computed(() => reviewStore.reviews.filter(r => r.status === 'approved').length)
const changesCount = computed(() => reviewStore.reviews.filter(r => r.status === 'changes_requested').length)

function formatStatus(s: string): string {
  return s.replace(/_/g, ' ')
}

function loadReviews() {
  reviewStore.fetchReviews(statusFilter.value)
}

onMounted(loadReviews)
</script>
