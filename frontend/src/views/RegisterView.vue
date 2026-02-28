<template>
  <div class="min-h-screen flex items-center justify-center px-4">
    <div class="glass glow-primary w-full max-w-md p-8 animate-fade-in">
      <div class="text-center mb-8">
        <div class="w-16 h-16 mx-auto rounded-2xl bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white font-bold text-2xl mb-4">
          CR
        </div>
        <h1 class="text-2xl font-bold">Create Account</h1>
        <p class="text-[var(--text-secondary)] mt-1">Join the code review platform</p>
      </div>

      <form @submit.prevent="handleRegister" class="space-y-5">
        <div>
          <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Username</label>
          <input v-model="form.username" type="text" class="input" placeholder="johndoe" required />
        </div>
        <div>
          <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Email</label>
          <input v-model="form.email" type="email" class="input" placeholder="you@example.com" required />
        </div>
        <div>
          <label class="block text-sm font-medium mb-2 text-[var(--text-secondary)]">Password</label>
          <input v-model="form.password" type="password" class="input" placeholder="••••••••" required minlength="6" />
        </div>

        <div v-if="error" class="text-red-400 text-sm bg-red-400/10 px-4 py-2 rounded-lg">
          {{ error }}
        </div>

        <button type="submit" :disabled="loading" class="btn btn-primary w-full justify-center text-base py-3">
          <svg v-if="loading" class="w-5 h-5 animate-spin" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
          </svg>
          {{ loading ? 'Creating account...' : 'Create Account' }}
        </button>
      </form>

      <p class="text-center mt-6 text-sm text-[var(--text-secondary)]">
        Already have an account?
        <router-link to="/login" class="text-indigo-400 hover:text-indigo-300 font-medium">Sign in</router-link>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, inject } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()
const router = useRouter()
const showToast = inject<(msg: string, type: string) => void>('showToast')

const form = ref({ username: '', email: '', password: '' })
const error = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  loading.value = true
  try {
    await authStore.register(form.value)
    showToast?.('Account created successfully!', 'success')
    router.push('/')
  } catch (e: any) {
    error.value = e.response?.data?.error || 'Registration failed'
  } finally {
    loading.value = false
  }
}
</script>
