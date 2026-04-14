type TimeOfDay = 'morning' | 'day' | 'evening' | 'night'

function getTimeOfDay(hour: number): TimeOfDay {
  if (hour >= 5 && hour < 12) return 'morning'
  if (hour >= 12 && hour < 17) return 'day'
  if (hour >= 17 && hour < 23) return 'evening'
  return 'night'
}

type GreetingFn = (name: string) => string

const greetings: Record<TimeOfDay, GreetingFn[]> = {
  morning: [
    name => `Доброе утро, ${name}!`,
    name => `${name}, доброе утро!`,
    name => `С добрым утром, ${name}!`,
    name => `Утро доброе, ${name}!`,
  ],
  day: [
    name => `Добрый день, ${name}!`,
    name => `${name}, добрый день!`,
    name => `Привет, ${name}!`,
    name => `${name}, рады вас видеть!`,
  ],
  evening: [
    name => `Добрый вечер, ${name}!`,
    name => `${name}, добрый вечер!`,
    name => `Вечер добрый, ${name}!`,
    name => `${name}, привет!`,
  ],
  night: [
    name => `Доброй ночи, ${name}!`,
    name => `${name}, не спится?`,
    name => `${name}, ещё не спите?`,
    name => `Привет, ${name}!`,
  ],
}

const taglines: Record<TimeOfDay, string[]> = {
  morning: [
    'Самое время собрать квиз на сегодня',
    'Утренний квиз бодрит не хуже кофе',
    'Пока голова свежая — запускайте квиз',
    'Начните день с чего-то интересного',
    'Кофе в одну руку, квиз — в другую',
  ],
  day: [
    'Может запустите квиз для команды?',
    'Отличный момент собрать друзей на квиз',
    'Разомните мозги — создайте новый квиз',
    'Как насчёт небольшого квиза?',
    'Пора проверить, кто тут самый умный',
  ],
  evening: [
    'Вечер + квиз = идеальное комбо',
    'Соберите друзей — проверим, кто тут эрудит',
    'Самое время расслабиться и поиграть',
    'Вечерний квиз — то, что нужно после рабочего дня',
    'Устройте вечеринку с квизом',
  ],
  night: [
    'Тишина — идеальное время собрать хитрый квиз',
    'Ночью вопросы сами приходят в голову',
    'Полуночный квиз — для настоящих ценителей',
    'Все спят, а вы — набираете очки',
    'Когда, если не сейчас?',
  ],
}

function pickRandom<T>(arr: T[]): T {
  return arr[Math.floor(Math.random() * arr.length)]!
}

export function getDashboardGreeting(name: string): { greeting: string; tagline: string } {
  const time = getTimeOfDay(new Date().getHours())
  return {
    greeting: pickRandom(greetings[time])(name),
    tagline: pickRandom(taglines[time]),
  }
}
