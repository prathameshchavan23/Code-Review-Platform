export interface User {
    id: string
    username: string
    email: string
    avatar_url?: string
    created_at?: string
}

export interface Review {
    id: string
    title: string
    description: string
    code_content: string
    language: string
    status: 'pending' | 'in_review' | 'approved' | 'changes_requested'
    author_id: string
    author_name: string
    created_at: string
    updated_at: string
    comment_count: number
}

export interface Comment {
    id: string
    review_id: string
    author_id: string
    author_name: string
    line_number: number
    content: string
    parent_id?: string
    created_at: string
}

export interface AnalysisResult {
    id: string
    review_id: string
    line_number: number
    severity: 'info' | 'warning' | 'error'
    message: string
    rule_name: string
    created_at: string
}

export interface Notification {
    id: string
    user_id: string
    type: string
    message: string
    review_id: string
    is_read: boolean
    created_at: string
}

export interface LoginPayload {
    email: string
    password: string
}

export interface RegisterPayload {
    username: string
    email: string
    password: string
}

export interface AuthResponse {
    token: string
    user: User
}
