export interface User {
  id: string
  vk_id: number | null
  display_name: string
  avatar_url: string | null
  is_guest: boolean
  created_at?: string
}

export interface Quiz {
  id: string
  organizer_id: string
  title: string
  description: string | null
  category: string | null
  time_per_question_sec: number
  reveal_duration_sec: number
  leaderboard_duration_sec: number
  allow_guests: boolean
  created_at: string
  updated_at: string
}

export interface AnswerOption {
  id: string
  question_id: string
  option_text: string
  is_correct: boolean
  order_index: number
}

export interface Question {
  id: string
  quiz_id: string
  order_index: number
  question_type: 'text' | 'image'
  question_text: string
  image_url: string | null
  answer_mode: 'single' | 'multiple'
  points: number
  created_at: string
  options: AnswerOption[]
}

export interface QuizWithQuestions extends Quiz {
  questions: Question[]
}

export interface SessionLookup {
  id: string
  room_code: string
  status: 'waiting' | 'active' | 'finished'
  quiz_title: string
  allow_guests: boolean
  player_count: number
}

export interface QuizSession {
  id: string
  quiz_id: string
  room_code: string
  status: 'waiting' | 'active' | 'finished'
  current_question_index: number
  started_at: string | null
  finished_at: string | null
  created_at: string
  organizer_id: string
}

export interface SessionParticipant {
  id: string
  quiz_session_id: string
  user_id: string
  score: number
  joined_at: string
}

export interface QuizWithStats extends Quiz {
  question_count: number
  session_count: number
}

export interface ActiveSession {
  id: string
  room_code: string
  status: 'waiting' | 'active' | 'finished'
  created_at: string
  quiz_title: string
  player_count: number
}

export interface ParticipationHistoryEntry {
  session_id: string
  quiz_title: string
  score: number
  joined_at: string
  finished_at: string | null
  player_count: number
  rank: number
}

export interface SessionResult {
  user_id: string
  display_name: string
  avatar_url: string | null
  score: number
  rank: number
  correct_answers: number
}

export interface Player {
  user_id: string
  display_name: string
  avatar_url: string | null
}

export interface LeaderboardEntry {
  user_id: string
  display_name: string
  avatar_url: string | null
  score: number
  rank: number
}

export interface GameQuestion {
  question_id: string
  question_text: string
  question_type: 'text' | 'image'
  image_url: string | null
  answer_mode: 'single' | 'multiple'
  options: { id: string; text: string; is_correct?: boolean }[]
  time_limit_sec: number
  question_index: number
  total_questions: number
}

export type GamePhase = 'lobby' | 'question' | 'reveal' | 'leaderboard' | 'finished'

export type ServerWSMessage =
  | { type: 'player_joined'; data: { user_id: string; display_name: string; avatar_url: string | null; player_count: number } }
  | { type: 'player_left'; data: { user_id: string; player_count: number } }
  | { type: 'player_kicked'; data: { user_id: string; player_count: number } }
  | { type: 'question_start'; data: { question_id: string; question_text: string; question_type: 'text' | 'image'; image_url: string | null; answer_mode: 'single' | 'multiple'; options: { id: string; text: string }[]; time_limit_sec: number; started_at: string; question_index: number; total_questions: number } }
  | { type: 'question_end'; data: { correct_options: string[]; options: { id: string; text: string; is_correct: boolean }[]; answer_stats?: Record<string, number>; reveal_duration_sec: number; started_at: string } }
  | { type: 'leaderboard'; data: { entries: LeaderboardEntry[]; display_duration_sec: number; started_at: string } }
  | { type: 'timer_paused'; data: { remaining_ms: number } }
  | { type: 'timer_resumed'; data: { remaining_ms: number; started_at: string } }
  | { type: 'answer_accepted'; data: { question_id: string; selected_option_ids?: string[] } }
  | { type: 'quiz_finished'; data: { leaderboard: LeaderboardEntry[] } }
  | { type: 'error'; data: { code: string; message: string } }

export type ClientWSMessage =
  | { type: 'submit_answer'; data: { question_id: string; option_ids: string[] } }
  | { type: 'start_quiz' }
  | { type: 'skip' }
  | { type: 'pause' }
  | { type: 'resume' }
  | { type: 'kick_player'; data: { user_id: string } }
  | { type: 'end_quiz' }
