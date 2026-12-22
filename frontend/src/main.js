import { createApp } from 'vue'
import App from './App.vue'

// Vuetify 3
import 'vuetify/styles'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import '@mdi/font/css/materialdesignicons.css'

const capsuleCorpDarkTheme = {
  dark: true,
  colors: {
    background: '#121212', // Fondos oscuros espaciales de Capsule Corp
    'on-background': '#FFFFFF',
    surface: '#1E1E2F',    // Tarjetas terminal espaciales
    'on-surface': '#FFFFFF',
    'surface-variant': '#26263A',
    'on-surface-variant': '#FFFFFF',
    primary: '#FF6F00',    // Naranja Dogi de Goku
    'on-primary': '#FFFFFF',
    secondary: '#0D47A1',  // Azul marino Saiyajin
    'on-secondary': '#FFFFFF',
    accent: '#00E676',     // Verde Shenlong / Piccolo
    'on-accent': '#000000',
    success: '#00E676',    // Verde victoria Shenlong
    'on-success': '#000000',
    error: '#FF3D00',      // Rojo advertencia / Kaioken
    'on-error': '#FFFFFF',
    warning: '#FFD700',    // Dorado Super Saiyajin
    'on-warning': '#000000',
    info: '#00E5FF',       // Cyan Capsule Corp
    'on-info': '#000000',
  },
}

const vuetify = createVuetify({
  components,
  directives,
  theme: {
    defaultTheme: 'capsuleCorpDarkTheme',
    themes: {
      capsuleCorpDarkTheme,
    },
  },
})

const app = createApp(App)
app.use(vuetify)
app.mount('#app')

if (import.meta.env.PROD && 'serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js').catch(() => {})
  })
}
