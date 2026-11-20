<template>
  <v-app class="capsule-app">
    <!-- BARRA SUPERIOR ESTILO CAPSULE CORP -->
    <v-app-bar flat color="#0D131F" class="border-b px-4">
      <v-avatar color="primary" size="42" class="mr-3 font-weight-black elevation-4">
        <span class="text-white text-h6 font-orbitron">CC</span>
      </v-avatar>
      <v-app-bar-title class="font-orbitron font-weight-black text-h6 tracking-wider">
        <span class="text-primary">CAPSULE CORP</span>
        <span class="text-white ml-2">TRAINING TRACKER</span>
      </v-app-bar-title>

      <v-spacer></v-spacer>

      <!-- Indicadores de Telemetría -->
      <v-chip color="secondary" variant="flat" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-database">
        SQLite Activo
      </v-chip>
      <v-chip color="accent" variant="outlined" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-brain">
        Llama-3.2 1B IA
      </v-chip>
      <v-chip color="error" variant="flat" size="small" class="font-weight-black font-orbitron" prepend-icon="mdi-weight-lifter">
        GRAVEDAD: 100G
      </v-chip>
    </v-app-bar>

    <!-- CONTENIDO PRINCIPAL (UNA SOLA VISTA) -->
    <v-main class="bg-background pa-4 pa-md-6">
      <v-container fluid class="max-width-container">
        <v-row>
          <!-- COLUMNA IZQUIERDA: FORMULARIO + TARJETA DE COACH -->
          <v-col cols="12" md="5">
            <!-- 1. FORMULARIO DE REGISTRO -->
            <v-card class="elevation-6 rounded-lg mb-6 card-terminal border-primary" color="surface">
              <v-card-item class="bg-primary-subtle py-3 border-b">
                <template v-slot:prepend>
                  <v-icon color="primary" class="mr-2">mdi-arm-flex</v-icon>
                </template>
                <v-card-title class="font-orbitron text-subtitle-1 font-weight-bold text-primary">
                  NUEVO REGISTRO DE CALISTENIA
                </v-card-title>
              </v-card-item>

              <v-card-text class="pa-5">
                <v-form @submit.prevent="submitWorkout" ref="workoutForm">
                  <!-- Selector de Ejercicio -->
                  <v-select
                    v-model="form.exercise_id"
                    :items="exercises"
                    item-title="name"
                    item-value="id"
                    label="Ejercicio de Calistenia"
                    variant="outlined"
                    density="comfortable"
                    color="primary"
                    class="mb-3"
                    :loading="loadingExercises"
                    prepend-inner-icon="mdi-dumbbell"
                    :rules="[v => !!v || 'Selecciona un ejercicio']"
                  >
                    <template v-slot:item="{ props, item }">
                      <v-list-item v-bind="props" :subtitle="item.raw.muscle_group">
                        <template v-slot:prepend>
                          <v-icon color="primary" size="small">mdi-chevron-right</v-icon>
                        </template>
                      </v-list-item>
                    </template>
                  </v-select>

                  <v-row dense>
                    <!-- Series -->
                    <v-col cols="6">
                      <v-text-field
                        v-model.number="form.sets"
                        label="Series"
                        type="number"
                        min="1"
                        variant="outlined"
                        density="comfortable"
                        color="primary"
                        prepend-inner-icon="mdi-repeat"
                        :rules="[v => v > 0 || 'Mínimo 1 serie']"
                      ></v-text-field>
                    </v-col>

                    <!-- Repeticiones -->
                    <v-col cols="6">
                      <v-text-field
                        v-model.number="form.reps"
                        label="Reps por Serie"
                        type="number"
                        min="1"
                        variant="outlined"
                        density="comfortable"
                        color="primary"
                        prepend-inner-icon="mdi-numeric"
                        :rules="[v => v > 0 || 'Mínimo 1 rep']"
                      ></v-text-field>
                    </v-col>
                  </v-row>

                  <!-- Preview de Volumen -->
                  <div class="d-flex justify-space-between align-center my-3 pa-3 rounded bg-surface-variant border">
                    <span class="text-caption text-grey-lighten-1 font-rajdhani text-uppercase">Volumen Proyectado:</span>
                    <v-chip color="warning" size="small" variant="flat" class="font-weight-black font-orbitron">
                      {{ computedVolume }} REPS
                    </v-chip>
                  </div>

                  <!-- Botón Registrar -->
                  <v-btn
                    type="submit"
                    color="primary"
                    size="large"
                    block
                    elevation="4"
                    class="font-orbitron font-weight-black text-button tracking-wider mt-4"
                    :loading="submitting"
                    prepend-icon="mdi-lightning-bolt"
                  >
                    REGISTRAR PODER DE PELEA
                  </v-btn>
                </v-form>
              </v-card-text>
            </v-card>

            <!-- 2. TARJETA DESTACADA DEL COACH DRAGON BALL -->
            <v-card
              v-if="activeWorkout"
              class="elevation-8 rounded-lg card-terminal"
              :class="activeWorkout.coach_name === 'Goku' ? 'border-goku' : 'border-vegeta'"
              color="surface"
            >
              <!-- Cabecera del Coach -->
              <div
                class="pa-4 d-flex align-center justify-space-between border-b"
                :class="activeWorkout.coach_name === 'Goku' ? 'bg-goku-header' : 'bg-vegeta-header'"
              >
                <div class="d-flex align-center">
                  <v-avatar size="48" class="mr-3 elevation-4 border" :color="activeWorkout.coach_name === 'Goku' ? '#FF7700' : '#1A237E'">
                    <v-icon size="28" color="white">
                      {{ activeWorkout.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                    </v-icon>
                  </v-avatar>
                  <div>
                    <div class="text-caption text-grey-lighten-2 font-rajdhani">RETROALIMENTACIÓN DE ENTRENAMIENTO</div>
                    <div class="font-orbitron font-weight-black text-h6 text-white">
                      COACH {{ activeWorkout.coach_name.toUpperCase() }}
                    </div>
                  </div>
                </div>

                <!-- Chip de Sobrecarga -->
                <v-chip
                  :color="activeWorkout.volume_diff > 0 ? 'accent' : (activeWorkout.volume_diff < 0 ? 'error' : 'secondary')"
                  variant="flat"
                  size="small"
                  class="font-weight-black font-orbitron"
                >
                  {{ activeWorkout.volume_diff > 0 ? `+${activeWorkout.volume_diff} REPS` : (activeWorkout.volume_diff < 0 ? `${activeWorkout.volume_diff} REPS` : 'NIVEL INICIAL') }}
                </v-chip>
              </div>

              <!-- Mensaje del Coach IA -->
              <v-card-text class="pa-5">
                <div class="quote-container pa-4 rounded mb-4">
                  <v-icon size="24" :color="activeWorkout.coach_name === 'Goku' ? 'primary' : 'secondary'" class="mr-2">mdi-format-quote-open</v-icon>
                  <p class="coach-quote text-body-1 font-italic text-white d-inline">
                    {{ activeWorkout.coach_message }}
                  </p>
                </div>

                <!-- Desglose de Métricas de la Sesión -->
                <v-row dense class="text-center">
                  <v-col cols="4">
                    <div class="stat-box pa-2 rounded">
                      <div class="text-caption text-grey font-rajdhani">EJERCICIO</div>
                      <div class="font-weight-bold text-subtitle-2 text-truncate text-white">{{ activeWorkout.exercise_name }}</div>
                    </div>
                  </v-col>
                  <v-col cols="4">
                    <div class="stat-box pa-2 rounded">
                      <div class="text-caption text-grey font-rajdhani">SERIES X REPS</div>
                      <div class="font-weight-bold text-subtitle-2 text-white">{{ activeWorkout.sets }} x {{ activeWorkout.reps }}</div>
                    </div>
                  </v-col>
                  <v-col cols="4">
                    <div class="stat-box pa-2 rounded">
                      <div class="text-caption text-grey font-rajdhani">VOLUMEN TOTAL</div>
                      <div class="font-weight-black text-subtitle-2 text-warning">{{ activeWorkout.total_volume }} reps</div>
                    </div>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- COLUMNA DERECHA: TABLA HISTORIAL DE ENTRENAMIENTOS -->
          <v-col cols="12" md="7">
            <v-card class="elevation-6 rounded-lg card-terminal border-secondary" color="surface">
              <v-card-item class="bg-secondary-subtle py-3 border-b">
                <template v-slot:prepend>
                  <v-icon color="secondary" class="mr-2">mdi-history</v-icon>
                </template>
                <v-card-title class="font-orbitron text-subtitle-1 font-weight-bold text-secondary">
                  REGISTRO HISTÓRICO DE PODER (SALA DE ENTRENAMIENTO)
                </v-card-title>
                <template v-slot:append>
                  <v-btn icon="mdi-refresh" variant="text" size="small" color="secondary" @click="fetchWorkouts" :loading="loadingWorkouts"></v-btn>
                </template>
              </v-card-item>

              <v-card-text class="pa-0">
                <v-table class="bg-transparent table-terminal" density="comfortable">
                  <thead>
                    <tr>
                      <th class="font-orbitron text-caption">FECHA</th>
                      <th class="font-orbitron text-caption">EJERCICIO</th>
                      <th class="font-orbitron text-caption text-center">SERIES x REPS</th>
                      <th class="font-orbitron text-caption text-center">VOLUMEN</th>
                      <th class="font-orbitron text-caption text-center">PROGRESO</th>
                      <th class="font-orbitron text-caption text-center">COACH</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-if="workouts.length === 0">
                      <td colspan="6" class="text-center py-6 text-grey">
                        <v-icon size="36" class="mb-2">mdi-clipboard-text-clock-outline</v-icon>
                        <div>No hay entrenamientos registrados aún. ¡Comienza ahora!</div>
                      </td>
                    </tr>
                    <tr v-for="item in workouts" :key="item.id" class="table-row-hover">
                      <!-- Fecha -->
                      <td class="text-caption font-rajdhani text-grey-lighten-1">
                        {{ formatDate(item.created_at) }}
                      </td>

                      <!-- Ejercicio -->
                      <td>
                        <div class="font-weight-bold text-white">{{ item.exercise_name }}</div>
                        <div class="text-caption text-grey">{{ item.muscle_group }}</div>
                      </td>

                      <!-- Series x Reps -->
                      <td class="text-center font-rajdhani font-weight-bold">
                        {{ item.sets }} x {{ item.reps }}
                      </td>

                      <!-- Volumen Total -->
                      <td class="text-center font-orbitron font-weight-bold text-warning">
                        {{ item.total_volume }}
                      </td>

                      <!-- Chip de Progreso (Sobrecarga Progresiva) -->
                      <td class="text-center">
                        <v-chip
                          v-if="item.volume_diff > 0"
                          color="accent"
                          size="x-small"
                          variant="flat"
                          class="font-weight-black font-orbitron"
                        >
                          +{{ item.volume_diff }}
                        </v-chip>
                        <v-chip
                          v-else-if="item.volume_diff < 0"
                          color="error"
                          size="x-small"
                          variant="flat"
                          class="font-weight-black font-orbitron"
                        >
                          {{ item.volume_diff }}
                        </v-chip>
                        <v-chip
                          v-else
                          color="secondary"
                          size="x-small"
                          variant="outlined"
                          class="font-weight-bold font-orbitron"
                        >
                          0
                        </v-chip>
                      </td>

                      <!-- Coach con Tooltip -->
                      <td class="text-center">
                        <v-tooltip :text="item.coach_message" location="top" max-width="320">
                          <template v-slot:activator="{ props }">
                            <v-chip
                              v-bind="props"
                              :color="item.coach_name === 'Goku' ? 'primary' : 'secondary'"
                              size="small"
                              variant="tonal"
                              class="font-weight-bold cursor-pointer"
                            >
                              <v-icon start size="small">
                                {{ item.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                              </v-icon>
                              {{ item.coach_name }}
                            </v-chip>
                          </template>
                        </v-tooltip>
                      </td>
                    </tr>
                  </tbody>
                </v-table>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
      </v-container>
    </v-main>

    <!-- NOTIFICACIONES SNACKBAR -->
    <v-snackbar v-model="snackbar.show" :color="snackbar.color" timeout="3500" location="bottom right">
      {{ snackbar.text }}
      <template v-slot:actions>
        <v-btn variant="text" @click="snackbar.show = false">Cerrar</v-btn>
      </template>
    </v-snackbar>
  </v-app>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import axios from 'axios'

// Configuración de la API del Backend (Fiber v3)
const API_BASE_URL = 'http://127.0.0.1:3000/api'

// Estado reactivo
const exercises = ref([])
const workouts = ref([])
const activeWorkout = ref(null)

const loadingExercises = ref(false)
const loadingWorkouts = ref(false)
const submitting = ref(false)

const form = ref({
  exercise_id: null,
  sets: 3,
  reps: 10,
})

const snackbar = ref({
  show: false,
  text: '',
  color: 'success',
})

// Cálculo reactivo de volumen proyectado
const computedVolume = computed(() => {
  const sets = Number(form.value.sets) || 0
  const reps = Number(form.value.reps) || 0
  return sets * reps
})

// 1. Obtener lista de ejercicios base (GET /api/exercises)
const fetchExercises = async () => {
  loadingExercises.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/exercises`)
    exercises.value = res.data
    if (exercises.value.length > 0 && !form.value.exercise_id) {
      form.value.exercise_id = exercises.value[0].id
    }
  } catch (err) {
    showSnackbar('Error al cargar ejercicios del servidor', 'error')
  } finally {
    loadingExercises.value = false
  }
}

// 2. Obtener historial de entrenamientos (GET /api/workouts)
const fetchWorkouts = async () => {
  loadingWorkouts.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/workouts?limit=15`)
    workouts.value = res.data
    // Si no hay workout activo seleccionado, mostramos el más reciente
    if (workouts.value.length > 0 && !activeWorkout.value) {
      activeWorkout.value = workouts.value[0]
    }
  } catch (err) {
    showSnackbar('Error al cargar historial de entrenamientos', 'error')
  } finally {
    loadingWorkouts.value = false
  }
}

// 3. Registrar nuevo entrenamiento (POST /api/workouts)
const submitWorkout = async () => {
  if (!form.value.exercise_id || form.value.sets <= 0 || form.value.reps <= 0) {
    showSnackbar('Por favor complete los campos con valores mayores a cero', 'error')
    return
  }

  submitting.value = true
  try {
    const payload = {
      exercise_id: form.value.exercise_id,
      sets: form.value.sets,
      reps: form.value.reps,
    }

    const res = await axios.post(`${API_BASE_URL}/workouts`, payload)
    activeWorkout.value = res.data

    showSnackbar(`¡Entrenamiento registrado! Coach ${res.data.coach_name} ha respondido.`, 'success')

    // Refrescar historial
    await fetchWorkouts()
  } catch (err) {
    const errorMsg = err.response?.data?.error || 'Error al conectar con el servidor backend'
    showSnackbar(errorMsg, 'error')
  } finally {
    submitting.value = false
  }
}

const showSnackbar = (text, color = 'success') => {
  snackbar.value.text = text
  snackbar.value.color = color
  snackbar.value.show = true
}

const formatDate = (isoString) => {
  if (!isoString) return ''
  const date = new Date(isoString)
  return date.toLocaleString('es-MX', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// Inicialización al montar el componente
onMounted(async () => {
  await fetchExercises()
  await fetchWorkouts()
})
</script>

<style scoped>
/* Tipografías Temáticas */
.font-orbitron {
  font-family: 'Orbitron', monospace, sans-serif !important;
}

.font-rajdhani {
  font-family: 'Rajdhani', sans-serif !important;
}

.capsule-app {
  background-color: #0b0f19 !important;
  font-family: 'Rajdhani', sans-serif;
}

.max-width-container {
  max-width: 1400px;
}

/* Bordes y Estilos Terminal Capsule Corp */
.card-terminal {
  border: 1px solid rgba(255, 255, 255, 0.08);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.border-primary {
  border-left: 4px solid #ff7700 !important;
}

.border-secondary {
  border-left: 4px solid #1a73e8 !important;
}

.border-goku {
  border: 2px solid #ff7700 !important;
  box-shadow: 0 0 15px rgba(255, 119, 0, 0.25) !important;
}

.border-vegeta {
  border: 2px solid #1a73e8 !important;
  box-shadow: 0 0 15px rgba(26, 115, 232, 0.25) !important;
}

.bg-primary-subtle {
  background-color: rgba(255, 119, 0, 0.08);
}

.bg-secondary-subtle {
  background-color: rgba(26, 115, 232, 0.08);
}

.bg-goku-header {
  background: linear-gradient(90deg, #e65100 0%, #ff8f00 100%);
}

.bg-vegeta-header {
  background: linear-gradient(90deg, #0d47a1 0%, #1976d2 100%);
}

.quote-container {
  background-color: rgba(0, 0, 0, 0.25);
  border-left: 3px solid #00e676;
}

.coach-quote {
  line-height: 1.6;
}

.stat-box {
  background-color: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.05);
}

/* Estilos de la Tabla */
.table-terminal th {
  color: #90a4ae !important;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1) !important;
}

.table-terminal td {
  border-bottom: 1px solid rgba(255, 255, 255, 0.05) !important;
}

.table-row-hover:hover {
  background-color: rgba(255, 119, 0, 0.05) !important;
}
</style>
