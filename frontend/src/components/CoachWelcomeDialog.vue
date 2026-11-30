<template>
  <v-dialog :model-value="modelValue" @update:model-value="$emit('update:modelValue', $event)" max-width="820" persistent>
    <v-card class="welcome-dialog-card rounded-xl border" color="#181E2E">
      <!-- Cabecera Festiva Capsule Corp -->
      <div class="welcome-banner pa-5 d-flex align-center justify-space-between border-b">
        <div class="d-flex align-center">
          <img
            src="/assets/329-3298481_capsule-corp-logo-png.png"
            alt="Capsule Corp Logo"
            class="welcome-cc-logo mr-3"
          />
          <div>
            <div class="text-caption font-orbitron text-info font-weight-bold tracking-wider">
              {{ isNew ? 'CUENTA SAIYAJIN ACTIVADA' : 'ACCESO CONFIRMADO • CÁMARA 100G' }}
            </div>
            <div class="font-orbitron font-weight-black text-h6 text-white">
              ¡BIENVENIDO, {{ (userName || 'GUERRERO').toUpperCase() }}!
            </div>
          </div>
        </div>

        <img
          src="/assets/dragon_ball_4_stars.png"
          alt="Esfera de 4 Estrellas"
          class="welcome-dragon-ball"
        />
      </div>

      <!-- Mensajes Duales de Goku y Vegeta -->
      <v-card-text class="pa-5">
        <div class="text-body-2 font-rajdhani text-grey-lighten-2 mb-4 text-center">
          Tus entrenadores personales ya están listos en la sala de gravedad para guiarte:
        </div>

        <v-row dense>
          <!-- Bienvenida de Coach Goku -->
          <v-col cols="12" md="6" class="pa-2">
            <div class="welcome-coach-box goku-welcome pa-4 rounded-lg h-100 d-flex flex-column">
              <div class="d-flex align-center mb-3">
                <img
                  src="/assets/Goku-Manga-PNG-Images-HD.png"
                  alt="Coach Goku"
                  class="welcome-coach-portrait mr-3"
                />
                <div>
                  <div class="font-orbitron font-weight-black text-subtitle-1 text-primary">
                    SON GOKU
                  </div>
                  <v-chip size="x-small" color="primary" variant="tonal" class="font-rajdhani font-weight-bold text-white">
                    Rutinas &amp; Motivación
                  </v-chip>
                </div>
              </div>
              <p class="text-body-2 font-rajdhani text-white mb-0 flex-grow-1 welcome-quote">
                "{{ gokuMessage }}"
              </p>
            </div>
          </v-col>

          <!-- Bienvenida de Coach Vegeta -->
          <v-col cols="12" md="6" class="pa-2">
            <div class="welcome-coach-box vegeta-welcome pa-4 rounded-lg h-100 d-flex flex-column">
              <div class="d-flex align-center mb-3">
                <img
                  src="/assets/kindpng_1098041.png"
                  alt="Coach Vegeta"
                  class="welcome-coach-portrait mr-3"
                />
                <div>
                  <div class="font-orbitron font-weight-black text-subtitle-1 text-info">
                    PRÍNCIPE VEGETA
                  </div>
                  <v-chip size="x-small" color="info" variant="tonal" class="font-rajdhani font-weight-bold text-white">
                    Técnica &amp; Prevención
                  </v-chip>
                </div>
              </div>
              <p class="text-body-2 font-rajdhani text-white mb-0 flex-grow-1 welcome-quote">
                "{{ vegetaMessage }}"
              </p>
            </div>
          </v-col>
        </v-row>
      </v-card-text>

      <v-card-actions class="pa-5 pt-2 justify-center">
        <v-btn
          color="primary"
          variant="flat"
          size="large"
          class="font-orbitron font-weight-black px-8 btn-glow-primary"
          @click="$emit('close')"
        >
          <v-icon start>mdi-flash</v-icon>
          ¡COMENZAR A ENTRENAR!
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup>
defineProps({
  modelValue: { type: Boolean, default: false },
  userName: { type: String, default: '' },
  isNew: { type: Boolean, default: false },
  gokuMessage: { type: String, default: '' },
  vegetaMessage: { type: String, default: '' }
})

defineEmits(['update:modelValue', 'close'])
</script>

<style scoped>
.welcome-dialog-card {
  border: 1px solid rgba(0, 229, 255, 0.35) !important;
  box-shadow: 0 0 36px rgba(0, 0, 0, 0.75) !important;
}

.welcome-banner {
  background: linear-gradient(90deg, #1b243b 0%, #141928 100%);
}

.welcome-cc-logo {
  height: 46px;
  width: auto;
  object-fit: contain;
}

.welcome-dragon-ball {
  width: 48px;
  height: 48px;
  object-fit: contain;
  filter: drop-shadow(0 0 12px rgba(255, 183, 3, 0.9));
}

.welcome-coach-box {
  background-color: #121726;
}

.goku-welcome {
  border: 1px solid rgba(255, 111, 0, 0.45);
  border-top: 4px solid #ff6f00;
}

.vegeta-welcome {
  border: 1px solid rgba(0, 229, 255, 0.45);
  border-top: 4px solid #0d47a1;
}

.welcome-coach-portrait {
  height: 82px;
  width: 68px;
  object-fit: contain;
  filter: drop-shadow(0 2px 8px rgba(0, 0, 0, 0.6));
}

.welcome-quote {
  line-height: 1.45;
  font-size: 0.98rem !important;
}

.btn-glow-primary {
  box-shadow: 0 0 18px rgba(255, 111, 0, 0.5) !important;
}

.font-orbitron {
  font-family: 'Orbitron', monospace, sans-serif !important;
}

.font-rajdhani {
  font-family: 'Rajdhani', sans-serif !important;
}
</style>
