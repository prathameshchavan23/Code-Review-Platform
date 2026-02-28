<template>
  <header class="glass-strong sticky top-0 z-50 border-b border-[var(--border)]">
    <div class="max-w-7xl mx-auto px-6 h-16 flex items-center justify-between">
      <!-- Logo -->
      <router-link to="/" class="flex items-center gap-3 group">
        <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white font-bold text-sm group-hover:scale-110 transition-transform">
          CR
        </div>
        <span class="text-lg font-bold bg-gradient-to-r from-indigo-400 to-purple-400 bg-clip-text text-transparent">
          CodeReview
        </span>
      </router-link>

      <!-- Navigation -->
      <nav class="flex items-center gap-6">
        <router-link to="/" class="text-sm text-[var(--text-secondary)] hover:text-[var(--text)] transition-colors flex items-center gap-2">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" />
          </svg>
          Dashboard
        </router-link>

        <router-link to="/reviews/new" class="btn btn-primary text-sm py-2 px-4">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          New Review
        </router-link>

        <!-- Notifications -->
        <router-link to="/notifications" class="relative text-[var(--text-secondary)] hover:text-[var(--text)] transition-colors">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
          </svg>
          <span v-if="notifStore.hasUnread"
            class="absolute -top-1 -right-1 w-4 h-4 bg-red-500 rounded-full text-[10px] flex items-center justify-center font-bold">
            {{ notifStore.unreadCount > 9 ? '9+' : notifStore.unreadCount }}
          </span>
        </router-link>

        <!-- User Menu -->
        <div class="flex items-center gap-3 ml-2">
          <div class="w-8 h-8 rounded-full bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white text-xs font-bold">
            {{ authStore.user?.username?.[0]?.toUpperCase() || 'U' }}
          </div>
          <span class="text-sm font-medium">{{ authStore.user?.username }}</span>
          <button @click="handleLogout" class="text-[var(--text-secondary)] hover:text-red-400 transition-colors text-sm">
            Logout
          </button>
        </div>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useNotificationStore } from '../stores/notification'

const authStore = useAuthStore()
const notifStore = useNotificationStore()
const router = useRouter()

onMounted(() => {
  notifStore.fetchNotifications()
  // Poll notifications every 30s
  setInterval(() => notifStore.fetchNotifications(), 30000)
})

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>
