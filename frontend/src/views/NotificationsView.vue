<template>
  <div class="max-w-3xl mx-auto px-6 py-8">
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold">Notifications</h1>
      <div class="flex items-center gap-2">
        <span class="text-sm text-[var(--text-secondary)]">
          {{ notifStore.unreadCount }} unread
        </span>
      </div>
    </div>

    <!-- Empty state -->
    <div v-if="notifStore.notifications.length === 0" class="glass p-16 text-center animate-fade-in">
      <svg class="w-16 h-16 mx-auto text-[var(--text-secondary)] mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
      </svg>
      <h3 class="text-lg font-semibold mb-2">No notifications</h3>
      <p class="text-[var(--text-secondary)]">You're all caught up!</p>
    </div>

    <!-- Notifications list -->
    <div v-else class="space-y-2">
      <div v-for="notif in notifStore.notifications" :key="getField(notif, 'id')"
        class="glass p-4 flex items-start gap-4 animate-fade-in transition-all cursor-pointer"
        :class="{ 'opacity-60': getField(notif, 'is_read') }"
        @click="handleClick(notif)"
      >
        <!-- Icon -->
        <div class="flex-shrink-0 w-10 h-10 rounded-full flex items-center justify-center"
          :class="{
            'bg-indigo-500/15 text-indigo-400': getField(notif, 'type') === 'comment',
            'bg-emerald-500/15 text-emerald-400': getField(notif, 'type') === 'analysis',
            'bg-amber-500/15 text-amber-400': getField(notif, 'type') === 'status_change',
          }"
        >
          <svg v-if="getField(notif, 'type') === 'comment'" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" />
          </svg>
          <svg v-else-if="getField(notif, 'type') === 'analysis'" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        </div>

        <div class="flex-1 min-w-0">
          <p class="text-sm">{{ getField(notif, 'message') }}</p>
          <p class="text-xs text-[var(--text-secondary)] mt-1">{{ formatTime(getField(notif, 'created_at')) }}</p>
        </div>

        <!-- Unread dot -->
        <div v-if="!getField(notif, 'is_read')" class="w-2 h-2 rounded-full bg-indigo-500 flex-shrink-0 mt-2"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useNotificationStore } from '../stores/notification'

const notifStore = useNotificationStore()
const router = useRouter()

// Helper for potential casing differences
function getField(obj: any, key: string): any {
  return obj?.[key]
}

function formatTime(ts: string): string {
  if (!ts) return ''
  try {
    const date = new Date(ts)
    const now = new Date()
    const diff = now.getTime() - date.getTime()
    const mins = Math.floor(diff / 60000)
    if (mins < 1) return 'just now'
    if (mins < 60) return `${mins}m ago`
    const hours = Math.floor(mins / 60)
    if (hours < 24) return `${hours}h ago`
    return date.toLocaleDateString()
  } catch {
    return ts
  }
}

function handleClick(notif: any) {
  const id = notif.id
  const reviewId = notif.review_id
  if (!notif.is_read) {
    notifStore.markAsRead(id)
  }
  if (reviewId) {
    router.push(`/reviews/${reviewId}`)
  }
}

onMounted(() => {
  notifStore.fetchNotifications()
})
</script>
