<template>
  <v-card
    class="elevation-8 rounded-lg card-terminal border"
    :class="session.coach_name === 'Goku' ? 'border-goku' : 'border-vegeta'"
    color="surface"
  >
    <!-- Cabecera del Coach -->
    <div
      class="pa-4 d-flex align-center justify-space-between border-b"
      :class="session.coach_name === 'Goku' ? 'bg-goku-header' : 'bg-vegeta-header'"
    >
      <div class="d-flex align-center">
        <v-avatar
          size="50"
          class="mr-3 elevation-4 border coach-avatar-frame"
          :color="session.coach_name === 'Goku' ? '#FF6F00' : '#0D47A1'"
        >
          <img
            :src="session.coach_name === 'Goku' ? '/assets/Goku-Manga-PNG-Images-HD.png' : '/assets/kindpng_1098041.png'"
            :alt="session.coach_name || 'Goku'"
            class="coach-avatar-thumb"
          />
        </v-avatar>
        <div>
          <div class="text-caption text-grey-lighten-2 font-rajdhani">
            DIAGNÓSTICO DEL COACH &bull; {{ formatDate(session.session_date) || session.session_date }}
          </div>
          <div class="font-orbitron font-weight-black text-subtitle-1 text-white">
            COACH {{ (session.coach_name || 'Goku').toUpperCase() }}
          </div>
        </div>
      </div>

      <v-chip
        :color="session.volume_diff > 0 ? 'accent' : (session.volume_diff < 0 ? 'error' : 'secondary')"
        variant="flat"
        size="small"
        class="font-weight-black font-orbitron"
      >
        {{ session.volume_diff > 0 ? `+${session.volume_diff} REPS` : (session.volume_diff < 0 ? `${session.volume_diff} REPS` : 'KI BASE') }}
      </v-chip>
    </div>

    <v-card-text class="pa-4">
      <!-- Balance Muscular y Cadencia -->
      <div class="d-flex align-center flex-wrap gap-2 mb-3">
        <v-chip size="small" color="info" variant="tonal" class="font-orbitron font-weight-bold text-white mr-1">
          <v-icon start size="small" color="info">mdi-scale-balance</v-icon>
          {{ session.balance_status || 'Evaluado' }}
        </v-chip>
        <v-chip
          v-if="hasText(session.training_pattern)"
          size="small"
          color="info"
          variant="outlined"
          prepend-icon="mdi-calendar-sync"
          class="font-rajdhani font-weight-bold text-white mr-1"
        >
          {{ session.training_pattern }}
        </v-chip>
        <v-chip
          v-if="hasText(session.recommended_return_date) || Number(session.recommended_return_days) > 0"
          size="small"
          color="warning"
          variant="tonal"
          prepend-icon="mdi-calendar-clock"
          class="font-rajdhani font-weight-bold text-white"
        >
          Regreso: {{ hasText(session.recommended_return_date) ? formatDate(session.recommended_return_date) : 'Programado' }}
          <span v-if="Number(session.recommended_return_days) > 0" class="ml-1">(+{{ Number(session.recommended_return_days) }}d)</span>
        </v-chip>
      </div>

      <!-- Cita Principal del Coach -->
      <div class="quote-container pa-3 rounded mb-3">
        <v-icon size="20" :color="session.coach_name === 'Goku' ? 'primary' : 'info'" class="mr-1">mdi-format-quote-open</v-icon>
        <p class="coach-quote text-body-2 font-italic text-white d-inline">
          {{ session.coach_feedback }}
        </p>
      </div>

      <!-- Sugerencia de Goku & Precaución de Vegeta (Siempre visibles y ordenadas) -->
      <div v-if="hasText(session.next_routine_suggestion)" class="goku-routine-box pa-3 rounded mb-3">
        <div class="d-flex align-center mb-1">
          <v-icon color="primary" size="18" class="mr-2">mdi-arm-flex</v-icon>
          <span class="font-orbitron text-caption font-weight-bold text-primary">
            PRÓXIMA RUTINA — GOKU
          </span>
        </div>
        <div class="text-body-2 font-rajdhani text-white">
          {{ session.next_routine_suggestion }}
        </div>
      </div>

      <div v-if="hasText(session.vegeta_precaution)" class="vegeta-precaution-alert pa-3 rounded mb-3">
        <div class="d-flex align-center mb-1">
          <v-icon color="warning" size="18" class="mr-2">mdi-shield-alert</v-icon>
          <span class="font-orbitron text-caption font-weight-bold text-warning">
            CUIDADOS &amp; PRECAUCIONES — VEGETA
          </span>
        </div>
        <div class="text-body-2 font-rajdhani text-white">
          {{ session.vegeta_precaution }}
        </div>
      </div>

      <!-- Panel desplegable limpio para no saturar visualmente con la ciencia RAG y la tabla -->
      <v-expansion-panels variant="accordion" class="mt-2 details-accordion">
        <v-expansion-panel bg-color="#141A2B" class="rounded-lg border">
          <v-expansion-panel-title class="font-orbitron text-caption font-weight-bold text-info py-2">
            <v-icon size="18" class="mr-2">mdi-clipboard-text-outline</v-icon>
            Ver Desglose de Ejercicios y Fundamento Científico
          </v-expansion-panel-title>
          <v-expansion-panel-text class="pt-2">
            <!-- Fundamento Científico & Acción -->
            <div
              v-if="hasText(session.scientific_rationale) || hasText(session.recommended_action)"
              class="science-rationale-box pa-3 rounded mb-3"
            >
              <div v-if="hasText(session.scientific_rationale)" :class="hasText(session.recommended_action) ? 'mb-2' : ''">
                <div class="font-orbitron text-caption font-weight-bold text-info mb-1">
                  FUNDAMENTO CIENTÍFICO:
                </div>
                <div class="text-body-2 font-rajdhani text-grey-lighten-3">
                  {{ session.scientific_rationale }}
                </div>
              </div>
              <div v-if="hasText(session.recommended_action)">
                <div class="font-orbitron text-caption font-weight-bold text-accent mb-1">
                  ACCIÓN RECOMENDADA:
                </div>
                <div class="text-body-2 font-rajdhani text-white">
                  {{ session.recommended_action }}
                </div>
              </div>
            </div>

            <!-- Fuentes RAG -->
            <div v-if="hasSources(session.rag_sources)" class="mb-3">
              <div class="text-caption font-orbitron font-weight-bold text-grey-lighten-2 mb-1">
                FUENTES CONSULTADAS:
              </div>
              <div class="d-flex align-center flex-wrap gap-1">
                <v-chip
                  v-for="src in session.rag_sources.filter(hasText)"
                  :key="src"
                  size="x-small"
                  color="accent"
                  variant="tonal"
                  link
                  :disabled="inspectorLoading"
                  class="font-rajdhani font-weight-bold text-white mr-1 mb-1 rag-source-chip"
                  prepend-icon="mdi-file-document-outline"
                  append-icon="mdi-open-in-new"
                  @click="$emit('inspect-source', src, session.training_pattern)"
                >
                  {{ src }}
                </v-chip>
              </div>
            </div>

            <!-- Tabla de Ejercicios -->
            <v-table density="compact" class="bg-surface-variant rounded">
              <thead>
                <tr>
                  <th class="text-left font-rajdhani text-caption text-grey-lighten-2">Ejercicio</th>
                  <th class="text-center font-rajdhani text-caption text-grey-lighten-2">Series x Reps</th>
                  <th class="text-right font-rajdhani text-caption text-grey-lighten-2">Volumen</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(ex, exIdx) in (session.exercises || [])" :key="ex.exercise_id || exIdx">
                  <td class="font-weight-bold text-caption text-white">{{ ex.exercise_name }}</td>
                  <td class="text-center text-caption text-grey-lighten-2">{{ ex.sets }} x {{ ex.reps }}</td>
                  <td class="text-right font-weight-bold text-caption text-warning">{{ ex.volume }} reps</td>
                </tr>
              </tbody>
            </v-table>
          </v-expansion-panel-text>
        </v-expansion-panel>
      </v-expansion-panels>
    </v-card-text>
  </v-card>
</template>

<script setup>
defineProps({
  session: { type: Object, required: true },
  inspectorLoading: { type: Boolean, default: false },
  formatDate: { type: Function, required: true }
})

defineEmits(['inspect-source'])

const hasText = (val) => typeof val === 'string' && val.trim().length > 0
const hasSources = (arr) => Array.isArray(arr) && arr.some(item => hasText(item))
</script>

<style scoped>
.card-terminal {
  border: 1px solid rgba(255, 255, 255, 0.08);
  background-color: #1e1e2f !important;
}

.border-goku {
  border: 2px solid #ff6f00 !important;
  box-shadow: 0 0 15px rgba(255, 111, 0, 0.28) !important;
}

.border-vegeta {
  border: 2px solid #0d47a1 !important;
  box-shadow: 0 0 15px rgba(13, 71, 161, 0.32) !important;
}

.bg-goku-header {
  background: linear-gradient(90deg, #b7410e 0%, #1e1e2f 100%) !important;
}

.bg-vegeta-header {
  background: linear-gradient(90deg, #0d47a1 0%, #1e1e2f 100%) !important;
}

.coach-avatar-frame {
  overflow: hidden;
  background-color: #151a2b !important;
  display: flex;
  align-items: center;
  justify-content: center;
}

.coach-avatar-thumb {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.quote-container {
  background: rgba(0, 0, 0, 0.3);
  border-left: 3px solid #ff6f00;
}

.goku-routine-box {
  background-color: #251B16;
  border: 1px solid rgba(255, 111, 0, 0.38);
  border-left: 4px solid #FF6F00;
}

.vegeta-precaution-alert {
  background-color: #152036;
  border: 1px solid rgba(255, 215, 0, 0.38);
  border-left: 4px solid #FFD700;
}

.science-rationale-box {
  background-color: #161E2E;
  border: 1px solid rgba(0, 229, 255, 0.28);
  border-left: 4px solid #00E5FF;
}

.font-orbitron {
  font-family: 'Orbitron', monospace, sans-serif !important;
}

.font-rajdhani {
  font-family: 'Rajdhani', sans-serif !important;
}
</style>
