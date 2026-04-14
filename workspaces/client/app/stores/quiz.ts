import { defineStore } from 'pinia'
import type { Quiz, QuizWithQuestions, Question, QuizSession } from '~/types'

const MIN_LOADING_MS = 400

export const useQuizStore = defineStore('quiz', () => {
  const api = useApi()

  const quiz = ref<QuizWithQuestions | null>(null)
  const quizzes = ref<Quiz[]>([])
  const isLoading = ref(false)

  async function fetchMyQuizzes() {
    isLoading.value = true
    const start = Date.now()
    try {
      quizzes.value = await api.get<Quiz[]>('/quizzes')
    } finally {
      const remaining = MIN_LOADING_MS - (Date.now() - start)
      if (remaining > 0) await new Promise(r => setTimeout(r, remaining))
      isLoading.value = false
    }
  }

  async function fetchQuiz(id: string) {
    isLoading.value = true
    const start = Date.now()
    try {
      quiz.value = await api.get<QuizWithQuestions>(`/quizzes/${id}`)
    } finally {
      const remaining = MIN_LOADING_MS - (Date.now() - start)
      if (remaining > 0) await new Promise(r => setTimeout(r, remaining))
      isLoading.value = false
    }
  }

  async function createQuiz(data: Partial<Quiz>): Promise<Quiz> {
    return await api.post<Quiz>('/quizzes', data as Record<string, unknown>)
  }

  async function updateQuiz(id: string, data: Partial<Quiz>): Promise<Quiz> {
    const updated = await api.put<Quiz>(`/quizzes/${id}`, data as Record<string, unknown>)
    if (quiz.value && quiz.value.id === id) {
      Object.assign(quiz.value, updated)
    }
    return updated
  }

  async function deleteQuiz(id: string): Promise<void> {
    await api.del(`/quizzes/${id}`)
    quizzes.value = quizzes.value.filter(q => q.id !== id)
  }

  async function addQuestion(quizId: string, data: {
    question_type: string
    question_text: string
    image_url?: string | null
    answer_mode: string
    points: number
    options: { text: string; is_correct: boolean }[]
  }): Promise<Question> {
    const question = await api.post<Question>(`/quizzes/${quizId}/questions`, data as Record<string, unknown>)
    if (quiz.value && quiz.value.id === quizId) {
      quiz.value.questions.push(question)
    }
    return question
  }

  async function updateQuestion(quizId: string, questionId: string, data: {
    question_type: string
    question_text: string
    image_url?: string | null
    answer_mode: string
    points: number
    options: { text: string; is_correct: boolean }[]
  }): Promise<Question> {
    const question = await api.put<Question>(`/quizzes/${quizId}/questions/${questionId}`, data as Record<string, unknown>)
    if (quiz.value && quiz.value.id === quizId) {
      const idx = quiz.value.questions.findIndex(q => q.id === questionId)
      if (idx !== -1) quiz.value.questions[idx] = question
    }
    return question
  }

  async function deleteQuestion(quizId: string, questionId: string): Promise<void> {
    await api.del(`/quizzes/${quizId}/questions/${questionId}`)
    if (quiz.value && quiz.value.id === quizId) {
      quiz.value.questions = quiz.value.questions.filter(q => q.id !== questionId)
    }
  }

  async function reorderQuestions(quizId: string, orders: { id: string; order_index: number }[]): Promise<void> {
    await api.put(`/quizzes/${quizId}/questions/reorder`, { orders } as Record<string, unknown>)
    if (quiz.value && quiz.value.id === quizId) {
      for (const order of orders) {
        const q = quiz.value.questions.find(q => q.id === order.id)
        if (q) q.order_index = order.order_index
      }
      quiz.value.questions.sort((a, b) => a.order_index - b.order_index)
    }
  }

  async function startSession(quizId: string): Promise<QuizSession> {
    return await api.post<QuizSession>(`/quizzes/${quizId}/start`)
  }

  return {
    quiz,
    quizzes,
    isLoading,
    fetchMyQuizzes,
    fetchQuiz,
    createQuiz,
    updateQuiz,
    deleteQuiz,
    addQuestion,
    updateQuestion,
    deleteQuestion,
    reorderQuestions,
    startSession,
  }
})
