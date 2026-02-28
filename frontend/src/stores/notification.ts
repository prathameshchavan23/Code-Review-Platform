import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Notification } from '../types'
import api from '../composables/useApi'

export const useNotificationStore = defineStore('notification', () => {
    const notifications = ref<Notification[]>([])
    const unreadCount = ref(0)

    const hasUnread = computed(() => unreadCount.value > 0)

    async function fetchNotifications() {
        try {
            const { data } = await api.get('/r/notifications')
            notifications.value = data.Notifications || []
            unreadCount.value = data.UnreadCount || 0
        } catch {
            /* ignore */
        }
    }

    async function markAsRead(id: string) {
        await api.put(`/r/notifications/${id}/read`)
        const notif = notifications.value.find(n => n.id === id)
        if (notif) {
            notif.is_read = true
            unreadCount.value = Math.max(0, unreadCount.value - 1)
        }
    }

    return { notifications, unreadCount, hasUnread, fetchNotifications, markAsRead }
})
