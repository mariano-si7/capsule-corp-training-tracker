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
    background: '#0B0F19', // Fondo cámara de gravedad
    surface: '#151C2C',    // Tarjetas estilo terminal
    'surface-variant': '#1E293B',
    primary: '#FF7700',    // Naranja Dogi de Goku
    secondary: '#1A73E8',  // Azul Saiyajin
    accent: '#00E676',     // Verde Shenlong / Piccolo
    success: '#00E676',    // Verde victoria
    error: '#FF3D00',      // Rojo advertencia / Kaioken
    warning: '#FFD600',    // Amarillo Super Saiyajin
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
