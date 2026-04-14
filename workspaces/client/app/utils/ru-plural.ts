export function ruPluralIndex(n: number): 0 | 1 | 2 {
  const v = Math.trunc(Math.abs(n))
  const m10 = v % 10
  const m100 = v % 100
  if (m10 === 1 && m100 !== 11) return 0
  if (m10 >= 2 && m10 <= 4 && (m100 < 10 || m100 >= 20)) return 1
  return 2
}

export function ruPlural(n: number, forms: readonly [string, string, string]): string {
  return forms[ruPluralIndex(n)]
}

export function ruNounWithPast(
  n: number,
  nounForms: readonly [string, string, string],
  pastForms: readonly [string, string],
): string {
  const noun = ruPlural(n, nounForms)
  const singularVerb = n !== 0 && n % 10 === 1 && n % 100 !== 11
  return `${noun} ${singularVerb ? pastForms[0] : pastForms[1]}`
}

export function ruQuizCreatedLabel(n: number): string {
  return ruNounWithPast(n, ['квиз', 'квиза', 'квизов'], ['создан', 'создано'])
}

export function ruQuizPlayedLabel(n: number): string {
  return ruNounWithPast(n, ['квиз', 'квиза', 'квизов'], ['пройден', 'пройдено'])
}

export const ruPlayers = (n: number) => ruPlural(n, ['игрок', 'игрока', 'игроков'])
export const ruPlayersGenitive = (n: number) => ruPlural(n, ['игрока', 'игроков', 'игроков'])
export const ruPoints = (n: number) => ruPlural(n, ['очко', 'очка', 'очков'])
export const ruQuestions = (n: number) => ruPlural(n, ['вопрос', 'вопроса', 'вопросов'])
export const ruSessions = (n: number) => ruPlural(n, ['сессия', 'сессии', 'сессий'])
export const ruCorrectAnswers = (n: number) =>
  ruPlural(n, ['правильный ответ', 'правильных ответа', 'правильных ответов'])
