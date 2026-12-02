export default defineNuxtConfig({
  modules: ['@nuxtjs/google-fonts'],
  css: ['~/assets/css/main.css'],
  googleFonts: { families: { Manrope: [400, 500, 600, 700, 800] } },
  // apiBase kosong = same-origin ("/api/..." lewat nginx). Override via NUXT_PUBLIC_API_BASE.
  runtimeConfig: { public: { apiBase: '' } },
  devServer: { port: Number(process.env.NUXT_PORT) || 3000 },
  // Tanpa nginx (dev lokal): /api diteruskan ke backend. Di produksi nginx menangani /api lebih dulu.
  routeRules: { '/api/**': { proxy: `${process.env.BACKEND_URL || 'http://localhost:8080'}/api/**` } },
  compatibilityDate: '2026-11-27'
})
