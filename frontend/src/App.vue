<template>
  <div class="min-h-screen bg-gradient-mesh">
    <AppHeader v-if="authStore.isAuthenticated" />
    <main :class="{ 'pt-4': !authStore.isAuthenticated }">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>

    <!-- Toast notifications -->
    <div class="toast-container">
      <TransitionGroup name="slide">
        <div v-for="toast in toasts" :key="toast.id" :class="['toast', `toast-${toast.type}`]">
          {{ toast.message }}
        </div>
      </TransitionGroup>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, provide, watch } from 'vue'
import { useAuthStore } from './stores/auth'
import { useWebSocket } from './composables/useWebSocket'
import AppHeader from './components/AppHeader.vue'

const authStore = useAuthStore()

interface Toast {
  id: number
  message: string
  type: 'success' | 'error' | 'info'
}

const toasts = ref<Toast[]>([])
let toastId = 0

function showToast(message: string, type: 'success' | 'error' | 'info' = 'info') {
  const id = ++toastId
  toasts.value.push({ id, message, type })
  setTimeout(() => {
    toasts.value = toasts.value.filter(t => t.id !== id)
  }, 4000)
}

provide('showToast', showToast)

// WebSocket for real-time updates
if (authStore.isAuthenticated) {
  const { messages } = useWebSocket()
  watch(messages, (msgs) => {
    if (msgs.length > 0) {
      const latest = msgs[msgs.length - 1]
      if (latest.type === 'comment_added') {
        showToast('New comment added', 'info')
      } else if (latest.type === 'review_created') {
        showToast('New review submitted', 'info')
      } else if (latest.type === 'status_changed') {
        showToast('Review status updated', 'info')
      }
    }
  })
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.slide-enter-active {
  animation: slideIn 0.3s ease-out;
}
.slide-leave-active {
  animation: slideIn 0.3s ease-out reverse;
}
</style>
