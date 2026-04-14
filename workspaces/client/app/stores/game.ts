import { defineStore } from 'pinia'
import type { Player, GameQuestion, LeaderboardEntry, GamePhase, ServerWSMessage, ClientWSMessage } from '~/types'

export const useGameStore = defineStore('game', () => {
  const ws = useWebSocket<ServerWSMessage, ClientWSMessage>()
  const countdown = useCountdown()

  const sessionId = ref<string | null>(null)
  const isOrganizer = ref(false)

  const phase = ref<GamePhase>('lobby')
  const players = ref<Player[]>([])
  const currentQuestion = ref<GameQuestion | null>(null)
  const correctOptionIds = ref<string[]>([])
  const answerStats = ref<Record<string, number>>({})
  const leaderboard = ref<LeaderboardEntry[]>([])
  const finalLeaderboard = ref<LeaderboardEntry[]>([])
  const hasAnswered = ref(false)
  const selectedOptionIds = ref<string[]>([])
  const isPaused = ref(false)
  const lastError = ref<string | null>(null)
  let pendingOptionIds: string[] = []

  ws.on('*', handleMessage)

  function connect(sid: string, organizer: boolean = false) {
    ws.disconnect()
    countdown.stop()

    sessionId.value = sid
    isOrganizer.value = organizer
    phase.value = 'lobby'
    players.value = []
    hasAnswered.value = false
    selectedOptionIds.value = []
    currentQuestion.value = null
    correctOptionIds.value = []
    answerStats.value = {}
    leaderboard.value = []
    finalLeaderboard.value = []
    isPaused.value = false
    lastError.value = null

    ws.connect(sid)
  }

  function disconnect() {
    sessionId.value = null
    ws.disconnect()
    countdown.stop()
  }

  function send(msg: ClientWSMessage) {
    ws.send(msg)
  }

  function handleMessage(msg: ServerWSMessage) {
    switch (msg.type) {
      case 'player_joined': {
        const d = msg.data
        if (!players.value.find(p => p.user_id === d.user_id)) {
          players.value.push({
            user_id: d.user_id,
            display_name: d.display_name,
            avatar_url: d.avatar_url,
          })
        }
        break
      }
      case 'player_left':
      case 'player_kicked':
        players.value = players.value.filter(p => p.user_id !== msg.data.user_id)
        break

      case 'question_start': {
        const d = msg.data
        phase.value = 'question'
        hasAnswered.value = false
        selectedOptionIds.value = []
        correctOptionIds.value = []
        answerStats.value = {}
        isPaused.value = false

        currentQuestion.value = {
          question_id: d.question_id,
          question_text: d.question_text,
          question_type: d.question_type,
          image_url: d.image_url || null,
          answer_mode: d.answer_mode,
          options: d.options.map(o => ({ id: o.id, text: o.text })),
          time_limit_sec: d.time_limit_sec,
          question_index: d.question_index,
          total_questions: d.total_questions,
        }

        countdown.start(d.started_at, d.time_limit_sec)
        break
      }

      case 'question_end': {
        const d = msg.data
        phase.value = 'reveal'
        isPaused.value = false
        correctOptionIds.value = d.correct_options
        answerStats.value = d.answer_stats ?? {}

        if (currentQuestion.value && d.options) {
          currentQuestion.value = {
            ...currentQuestion.value,
            options: d.options.map(o => ({
              id: o.id,
              text: o.text,
              is_correct: o.is_correct,
            })),
          }
        }

        if (d.reveal_duration_sec > 0) {
          countdown.start(d.started_at, d.reveal_duration_sec)
        } else {
          countdown.stop()
        }
        break
      }

      case 'leaderboard':
        phase.value = 'leaderboard'
        isPaused.value = false
        leaderboard.value = msg.data.entries
        if (msg.data.display_duration_sec > 0) {
          countdown.start(msg.data.started_at, msg.data.display_duration_sec)
        }
        break

      case 'answer_accepted':
        if (currentQuestion.value && msg.data.question_id === currentQuestion.value.question_id) {
          hasAnswered.value = true
          selectedOptionIds.value = msg.data.selected_option_ids ?? pendingOptionIds
          pendingOptionIds = []
        }
        break

      case 'timer_paused':
        isPaused.value = true
        countdown.pause(msg.data.remaining_ms / 1000)
        break

      case 'timer_resumed':
        isPaused.value = false
        countdown.resume(msg.data.started_at, msg.data.remaining_ms / 1000)
        break

      case 'quiz_finished':
        phase.value = 'finished'
        countdown.stop()
        ws.stopReconnect()
        finalLeaderboard.value = msg.data.leaderboard
        break

      case 'error':
        lastError.value = msg.data.message
        break
    }
  }

  function submitAnswer(questionId: string, optionIds: string[]) {
    if (isOrganizer.value || hasAnswered.value) return
    pendingOptionIds = [...optionIds]
    send({ type: 'submit_answer', data: { question_id: questionId, option_ids: optionIds } })
  }

  function startQuiz() { send({ type: 'start_quiz' }) }
  function skip() { send({ type: 'skip' }) }
  function pauseGame() { send({ type: 'pause' }) }
  function resumeGame() { send({ type: 'resume' }) }
  function kickPlayer(userId: string) { send({ type: 'kick_player', data: { user_id: userId } }) }
  function endQuiz() { send({ type: 'end_quiz' }) }

  function reset() {
    disconnect()
    phase.value = 'lobby'
    currentQuestion.value = null
    correctOptionIds.value = []
    answerStats.value = {}
    leaderboard.value = []
    finalLeaderboard.value = []
    players.value = []
    hasAnswered.value = false
    selectedOptionIds.value = []
    isPaused.value = false
    isOrganizer.value = false
    lastError.value = null
  }

  return {
    isConnected: ws.isConnected,
    sessionId: readonly(sessionId),
    isOrganizer: readonly(isOrganizer),
    phase: readonly(phase),
    players,
    currentQuestion: readonly(currentQuestion),
    correctOptionIds: readonly(correctOptionIds),
    answerStats: readonly(answerStats),
    leaderboard: readonly(leaderboard),
    finalLeaderboard: readonly(finalLeaderboard),
    hasAnswered: readonly(hasAnswered),
    selectedOptionIds: readonly(selectedOptionIds),
    isPaused: readonly(isPaused),
    lastError: readonly(lastError),
    countdownRemaining: countdown.remaining,
    countdownTotal: countdown.total,
    countdownRunning: countdown.isRunning,
    countdownProgress: countdown.progress,
    connect,
    disconnect,
    submitAnswer,
    startQuiz,
    skip,
    pauseGame,
    resumeGame,
    kickPlayer,
    endQuiz,
    reset,
  }
})
