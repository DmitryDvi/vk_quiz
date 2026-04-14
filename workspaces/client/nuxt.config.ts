export default defineNuxtConfig({
  compatibilityDate: '2026-04-12',
  ssr: false,
  devtools: { enabled: false },

  modules: [
    '@nuxt/fonts',
    '@nuxt/ui',
    '@pinia/nuxt',
  ],

  css: ['~/assets/css/main.css'],

  runtimeConfig: {
    public: {
      apiUrl: process.env.NUXT_PUBLIC_API_URL || '/api',
      wsUrl: process.env.NUXT_PUBLIC_WS_URL || '',
      vkClientId: process.env.NUXT_PUBLIC_VK_CLIENT_ID || '',
    },
  },

  fonts: {
    families: [
      { name: 'DM Sans', provider: 'google', weights: [400, 500, 600, 700, 800, 900] },
    ],
  },

  ui: {
    colorMode: true,
  },

  icon: {
    clientBundle: {
      scan: true,
      sizeLimitKb: 0,
    },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'ru' },
      title: 'VK Quiz',
      meta: [
        { name: 'description', content: 'Платформа для проведения интерактивных квизов в реальном времени' },
      ],
    },
    pageTransition: { name: 'page', mode: 'out-in' },
    layoutTransition: { name: 'layout', mode: 'out-in' },
  },

  routeRules: {
    '/_nuxt/**': { headers: { 'cache-control': 'max-age=31536000, immutable' } },
    '/_fonts/**': { headers: { 'cache-control': 'max-age=31536000, immutable' } },
  },

  nitro: {
    devProxy: {
      '/api': {
        target: 'http://localhost:8080/api',
        changeOrigin: true,
      },
      '/uploads': {
        target: 'http://localhost:8080/uploads',
        changeOrigin: true,
      },
    },
  },
})
