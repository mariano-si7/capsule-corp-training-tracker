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
    surface: '#1E1E2F',    // Tarjetas terminal espaciales
    'surface-variant': '#26263A',
    primary: '#FF6F00',    // Naranja Dogi de Goku
    secondary: '#0D47A1',  // Azul marino Saiyajin
    accent: '#00E676',     // Verde Shenlong / Piccolo
    success: '#00E676',    // Verde victoria Shenlong
    error: '#FF3D00',      // Rojo advertencia / Kaioken
    warning: '#FFD700',    // Dorado Super Saiyajin
    info: '#00E5FF',       // Cyan Capsule Corp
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
