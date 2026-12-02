export default defineNuxtConfig({
  modules: ['@nuxtjs/google-fonts'],
  css: ['~/assets/css/main.css'],
  googleFonts: { families: { Manrope: [400, 500, 600, 700, 800] } },
  runtimeConfig: { public: { apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080' } },
  compatibilityDate: '2026-11-27'
})
