<template>
  <div class="auth-gate-wrapper d-flex align-center justify-center pa-4">
    <v-card class="auth-card elevation-12 rounded-xl border-primary" color="surface" max-width="460" width="100%">
      <!-- Cabecera Oficial Capsule Corp -->
      <div class="auth-header pa-6 text-center border-b">
        <img
          src="/assets/329-3298481_capsule-corp-logo-png.png"
          alt="Capsule Corp Logo"
          class="auth-logo mb-3"
        />
        <div class="font-orbitron font-weight-black text-h5 tracking-wider">
          <span class="text-primary">CAPSULE CORP</span>
        </div>
        <div class="font-orbitron font-weight-bold text-subtitle-2 text-white mt-1">
          TRAINING TRACKER &bull; CÁMARA 100G
        </div>
        <div class="text-caption text-grey-lighten-1 font-rajdhani mt-1">
          Inicia sesión o crea tu cuenta para entrenar con Goku y Vegeta
        </div>
      </div>

      <!-- Selector Limpio: Iniciar Sesión / Crear Cuenta -->
      <v-tabs
        v-model="mode"
        bg-color="#141928"
        color="primary"
        slider-color="primary"
        grow
        class="border-b"
        @update:model-value="errorMsg = ''"
      >
        <v-tab value="login" class="font-orbitron font-weight-bold text-caption">
          <v-icon start size="18">mdi-login</v-icon>
          Iniciar Sesión
        </v-tab>
        <v-tab value="register" class="font-orbitron font-weight-bold text-caption">
          <v-icon start size="18">mdi-account-plus</v-icon>
          Crear Cuenta
        </v-tab>
      </v-tabs>

      <v-card-text class="pa-6">
        <v-alert
          v-if="errorMsg"
          type="error"
          variant="tonal"
          density="compact"
          class="mb-4 font-rajdhani text-white auth-error-alert"
          closable
          @click:close="errorMsg = ''"
        >
          {{ errorMsg }}
        </v-alert>

        <v-form @submit.prevent="submitAuth">
          <!-- Nombre visible solo al registrarse -->
          <v-expand-transition>
            <div v-if="mode === 'register'">
              <v-text-field
                v-model="form.displayName"
                label="Tu Nombre o Apodo de Guerrero"
                placeholder="Ej: Gohan, Trunks, Alex..."
                variant="outlined"
                density="comfortable"
                color="primary"
                prepend-inner-icon="mdi-badge-account-outline"
                class="mb-3"
                :disabled="loading"
                hint="Así te saludarán Goku y Vegeta al entrar"
                persistent-hint
              ></v-text-field>
            </div>
          </v-expand-transition>

          <v-text-field
            v-model="form.username"
            label="Usuario"
            placeholder="Ej: guerrero_z"
            variant="outlined"
            density="comfortable"
            color="primary"
            prepend-inner-icon="mdi-account-outline"
            class="mb-3"
            autocomplete="username"
            :disabled="loading"
          ></v-text-field>

          <v-text-field
            v-model="form.password"
            label="Contraseña"
            placeholder="Mínimo 4 caracteres"
            :type="showPassword ? 'text' : 'password'"
            variant="outlined"
            density="comfortable"
            color="primary"
            prepend-inner-icon="mdi-lock-outline"
            :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
            @click:append-inner="showPassword = !showPassword"
            class="mb-5"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            :disabled="loading"
          ></v-text-field>

          <v-btn
            type="submit"
            color="primary"
            size="large"
            block
            elevation="6"
            class="font-orbitron font-weight-black tracking-wider btn-glow-primary"
            :loading="loading"
            :disabled="loading"
          >
            <v-icon start size="20">
              {{ mode === 'login' ? 'mdi-rocket-launch' : 'mdi-shield-star' }}
            </v-icon>
            {{ mode === 'login' ? 'ENTRAR A LA CÁMARA' : 'CREAR CUENTA SAIYAJIN' }}
          </v-btn>
        </v-form>

        <!-- Vista previa amigable de los coaches -->
        <div class="auth-coaches-footer mt-5 pt-4 border-t d-flex align-center justify-center">
          <div class="d-flex align-center">
            <v-avatar size="36" class="mr-2 border" color="#151a2b">
              <img src="/assets/Goku-Manga-PNG-Images-HD.png" alt="Goku" class="mini-coach-img" />
            </v-avatar>
            <span class="text-caption font-rajdhani text-grey-lighten-1">Coach Goku</span>
          </div>
          <span class="text-grey-lighten-1 mx-4">&bull;</span>
          <div class="d-flex align-center">
            <v-avatar size="36" class="mr-2 border" color="#151a2b">
              <img src="/assets/kindpng_1098041.png" alt="Vegeta" class="mini-coach-img" />
            </v-avatar>
            <span class="text-caption font-rajdhani text-grey-lighten-1">Coach Vegeta</span>
          </div>
        </div>
      </v-card-text>
    </v-card>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import axios from 'axios'

const props = defineProps({
  apiBaseUrl: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['authenticated'])

const mode = ref('login')
const showPassword = ref(false)
const loading = ref(false)
const errorMsg = ref('')

const form = reactive({
  username: '',
  displayName: '',
  password: ''
})

const submitAuth = async () => {
  errorMsg.value = ''
  const username = form.username.trim()
  const password = form.password

  if (username.length < 3) {
    errorMsg.value = 'El usuario debe tener al menos 3 caracteres.'
    return
  }
  if (password.length < 4) {
    errorMsg.value = 'La contraseña debe tener al menos 4 caracteres.'
    return
  }

  loading.value = true
  try {
    const endpoint = mode.value === 'register' ? '/auth/register' : '/auth/login'
    const payload = mode.value === 'register'
      ? { username, display_name: form.displayName.trim() || username, password }
      : { username, password }

    const res = await axios.post(`${props.apiBaseUrl}${endpoint}`, payload)
    emit('authenticated', res.data)
  } catch (err) {
    errorMsg.value = err.response?.data?.error || 'No se pudo completar la autenticación. Intenta de nuevo.'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-gate-wrapper {
  min-height: 100vh;
  background:
    radial-gradient(circle at 20% 20%, rgba(255, 111, 0, 0.14), transparent 45%),
    radial-gradient(circle at 80% 80%, rgba(13, 71, 161, 0.2), transparent 50%),
    #121212;
}

.auth-card {
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-top: 4px solid #ff6f00;
  overflow: hidden;
}

.auth-header {
  background: linear-gradient(180deg, #161d30 0%, #1e1e2f 100%);
}

.auth-logo {
  height: 60px;
  width: auto;
  object-fit: contain;
  filter: drop-shadow(0 2px 10px rgba(0, 168, 255, 0.5));
}

.btn-glow-primary {
  box-shadow: 0 0 16px rgba(255, 111, 0, 0.45) !important;
}

.mini-coach-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.auth-error-alert {
  background-color: rgba(255, 61, 0, 0.16) !important;
  border: 1px solid rgba(255, 61, 0, 0.45);
}

.font-orbitron {
  font-family: 'Orbitron', monospace, sans-serif !important;
}

.font-rajdhani {
  font-family: 'Rajdhani', sans-serif !important;
}
</style>
