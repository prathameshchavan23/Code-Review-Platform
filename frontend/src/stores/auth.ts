import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User, LoginPayload, RegisterPayload, AuthResponse } from '../types'
import api from '../composables/useApi'

export const useAuthStore = defineStore('auth', () => {
    const user = ref<User | null>(null)
    const token = ref<string | null>(null)

    // Initialize from localStorage
    const savedToken = localStorage.getItem('token')
    const savedUser = localStorage.getItem('user')
    if (savedToken) token.value = savedToken
    if (savedUser) {
        try { user.value = JSON.parse(savedUser) } catch { /* ignore */ }
    }

    const isAuthenticated = computed(() => !!token.value)

    async function login(payload: LoginPayload) {
        const { data } = await api.post<AuthResponse>('/o/login', payload)
        token.value = data.token
        user.value = data.user
        localStorage.setItem('token', data.token)
        localStorage.setItem('user', JSON.stringify(data.user))
    }

    async function register(payload: RegisterPayload) {
        const { data } = await api.post<AuthResponse>('/o/register', payload)
        token.value = data.token
        user.value = data.user
        localStorage.setItem('token', data.token)
        localStorage.setItem('user', JSON.stringify(data.user))
    }

    function logout() {
        token.value = null
        user.value = null
        localStorage.removeItem('token')
        localStorage.removeItem('user')
    }

    return { user, token, isAuthenticated, login, register, logout }
})
