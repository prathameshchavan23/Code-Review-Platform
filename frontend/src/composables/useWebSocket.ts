import { ref, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '../stores/auth'

export function useWebSocket() {
    const connected = ref(false)
    const messages = ref<any[]>([])
    let ws: WebSocket | null = null
    let reconnectTimer: number | null = null

    const connect = () => {
        const authStore = useAuthStore()
        if (!authStore.user) return

        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
        const wsUrl = `${protocol}//${window.location.host}/ws?user_id=${authStore.user.id}`

        ws = new WebSocket(wsUrl)

        ws.onopen = () => {
            connected.value = true
            console.log('WebSocket connected')
        }

        ws.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data)
                messages.value.push(data)
                // Keep only last 100 messages
                if (messages.value.length > 100) {
                    messages.value = messages.value.slice(-100)
                }
            } catch (e) {
                console.error('Failed to parse WebSocket message:', e)
            }
        }

        ws.onclose = () => {
            connected.value = false
            console.log('WebSocket disconnected, reconnecting in 3s...')
            reconnectTimer = window.setTimeout(connect, 3000)
        }

        ws.onerror = (error) => {
            console.error('WebSocket error:', error)
        }
    }

    const disconnect = () => {
        if (reconnectTimer) {
            clearTimeout(reconnectTimer)
            reconnectTimer = null
        }
        if (ws) {
            ws.close()
            ws = null
        }
        connected.value = false
    }

    onMounted(connect)
    onUnmounted(disconnect)

    return { connected, messages, connect, disconnect }
}
