import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Review, Comment } from '../types'
import api from '../composables/useApi'

export const useReviewStore = defineStore('review', () => {
    const reviews = ref<Review[]>([])
    const currentReview = ref<Review | null>(null)
    const comments = ref<Comment[]>([])
    const totalReviews = ref(0)
    const loading = ref(false)

    async function fetchReviews(status?: string) {
        loading.value = true
        try {
            const params: any = {}
            if (status) params.status = status
            const { data } = await api.get('/r/reviews', { params })
            reviews.value = data.Reviews || []
            totalReviews.value = data.Total || 0
        } finally {
            loading.value = false
        }
    }

    async function fetchReview(id: string) {
        loading.value = true
        try {
            const { data } = await api.get(`/r/reviews/${id}`)
            currentReview.value = data
        } finally {
            loading.value = false
        }
    }

    async function createReview(payload: { title: string; description: string; code_content: string; language: string }) {
        const { data } = await api.post('/r/reviews', payload)
        return data
    }

    async function fetchComments(reviewId: string) {
        const { data } = await api.get(`/r/reviews/${reviewId}/comments`)
        comments.value = data.Comments || []
    }

    async function addComment(reviewId: string, lineNumber: number, content: string, parentId?: string) {
        const { data } = await api.post(`/r/reviews/${reviewId}/comments`, {
            line_number: lineNumber,
            content,
            parent_id: parentId,
        })
        comments.value.push(data)
        return data
    }

    async function updateStatus(reviewId: string, status: string) {
        const { data } = await api.put(`/r/reviews/${reviewId}/status`, { status })
        currentReview.value = data
        return data
    }

    return {
        reviews, currentReview, comments, totalReviews, loading,
        fetchReviews, fetchReview, createReview, fetchComments, addComment, updateStatus,
    }
})
