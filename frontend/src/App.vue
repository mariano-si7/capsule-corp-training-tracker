<template>
  <v-app class="capsule-app">
    <!-- BARRA SUPERIOR ESTILO CAPSULE CORP -->
    <v-app-bar flat color="#0B0F19" class="border-b px-3 px-md-4" height="68">
      <div class="d-flex align-center">
        <!-- Logo Capsule Corp -->
        <v-avatar color="primary" size="44" class="mr-3 font-weight-black elevation-6 border-gold">
          <span class="text-white text-h6 font-orbitron">CC</span>
        </v-avatar>
        <div>
          <v-app-bar-title class="font-orbitron font-weight-black text-h6 tracking-wider d-flex align-center">
            <span class="text-primary">CAPSULE CORP</span>
            <span class="text-white ml-2">TRAINING TRACKER</span>
          </v-app-bar-title>
          <div class="text-caption text-grey-lighten-1 font-rajdhani d-none d-sm-block">
            SISTEMA BIOMÉTRICO DE GRAVEDAD AUMENTADA &amp; MOTOR RAG
          </div>
        </div>
      </div>

      <v-spacer></v-spacer>

      <!-- Indicadores de Telemetría Dragon Ball -->
      <div class="d-none d-md-flex align-center">
        <v-chip color="secondary" variant="flat" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-database">
          SQLite v3
        </v-chip>
        <v-chip color="accent" variant="outlined" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-brain">
          RAG Vectorial
        </v-chip>
        <v-chip color="primary" variant="tonal" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-account-supervisor">
          Coaches: Goku &amp; Vegeta
        </v-chip>
        <v-chip color="error" variant="flat" size="small" class="font-weight-black font-orbitron elevation-2" prepend-icon="mdi-weight-lifter">
          GRAVEDAD: 100G
        </v-chip>
      </div>
    </v-app-bar>

    <!-- CONTENIDO PRINCIPAL -->
    <v-main class="bg-background pa-3 pa-md-5">
      <v-container fluid class="max-width-container pa-0">
        <v-row dense>
          <!-- PANEL IZQUIERDO: FORMULARIO DE REGISTRO + TARJETA DEL COACH ACTIVO -->
          <v-col cols="12" lg="4" md="5" class="pr-md-3">
            <!-- 1. FORMULARIO DE REGISTRO DE ENTRENAMIENTO -->
            <v-card class="elevation-8 rounded-lg mb-4 card-terminal border-primary" color="surface">
              <v-card-item class="bg-primary-subtle py-3 border-b">
                <template v-slot:prepend>
                  <v-icon color="primary" class="mr-2" size="24">mdi-lightning-bolt</v-icon>
                </template>
                <v-card-title class="font-orbitron text-subtitle-1 font-weight-bold text-primary">
                  REGISTRO DE PODER (KI)
                </v-card-title>
                <v-card-subtitle class="font-rajdhani text-caption text-grey-lighten-1">
                  Ingresa tu sesión en la cámara de gravedad
                </v-card-subtitle>
              </v-card-item>

              <v-card-text class="pa-4 pa-sm-5">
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
                        label="Reps x Serie"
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

                  <!-- Proyección de Volumen Dinámico -->
                  <div class="d-flex justify-space-between align-center my-3 pa-3 rounded bg-surface-variant border">
                    <span class="text-caption text-grey-lighten-1 font-rajdhani text-uppercase">Volumen Proyectado:</span>
                    <v-chip color="warning" size="small" variant="flat" class="font-weight-black font-orbitron">
                      {{ computedVolume }} REPS
                    </v-chip>
                  </div>

                  <!-- Botón Registrar Ki -->
                  <v-btn
                    type="submit"
                    color="primary"
                    size="large"
                    block
                    elevation="6"
                    class="font-orbitron font-weight-black text-button tracking-wider mt-2 btn-glow-primary"
                    :loading="submitting"
                    prepend-icon="mdi-lightning-bolt"
                  >
                    REGISTRAR KI
                  </v-btn>
                </v-form>
              </v-card-text>
            </v-card>

            <!-- 2. TARJETA DESTACADA DEL COACH ACTIVO -->
            <v-card
              v-if="activeWorkout"
              class="elevation-8 rounded-lg card-terminal mb-4"
              :class="activeWorkout.coach_name === 'Goku' ? 'border-goku' : 'border-vegeta'"
              color="surface"
            >
              <!-- Cabecera del Coach -->
              <div
                class="pa-4 d-flex align-center justify-space-between border-b"
                :class="activeWorkout.coach_name === 'Goku' ? 'bg-goku-header' : 'bg-vegeta-header'"
              >
                <div class="d-flex align-center">
                  <v-avatar size="46" class="mr-3 elevation-4 border" :color="activeWorkout.coach_name === 'Goku' ? '#FF6F00' : '#0D47A1'">
                    <v-icon size="28" color="white">
                      {{ activeWorkout.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                    </v-icon>
                  </v-avatar>
                  <div>
                    <div class="text-caption text-grey-lighten-2 font-rajdhani">RESPUESTA DEL COACH</div>
                    <div class="font-orbitron font-weight-black text-subtitle-1 text-white">
                      COACH {{ activeWorkout.coach_name.toUpperCase() }}
                    </div>
                  </div>
                </div>

                <!-- Chip de Variación de Volumen (Sobrecarga) -->
                <v-chip
                  :color="activeWorkout.volume_diff > 0 ? 'accent' : (activeWorkout.volume_diff < 0 ? 'error' : 'secondary')"
                  variant="flat"
                  size="small"
                  class="font-weight-black font-orbitron"
                >
                  {{ activeWorkout.volume_diff > 0 ? `+${activeWorkout.volume_diff} REPS` : (activeWorkout.volume_diff < 0 ? `${activeWorkout.volume_diff} REPS` : 'NIVEL BASE') }}
                </v-chip>
              </div>

              <!-- Mensaje del Coach IA -->
              <v-card-text class="pa-4">
                <div class="quote-container pa-3 rounded mb-3">
                  <v-icon size="20" :color="activeWorkout.coach_name === 'Goku' ? 'primary' : 'info'" class="mr-1">mdi-format-quote-open</v-icon>
                  <p class="coach-quote text-body-2 font-italic text-white d-inline">
                    {{ activeWorkout.coach_message }}
                  </p>
                </div>

                <!-- Desglose de Métricas de la Sesión -->
                <v-row dense class="text-center">
                  <v-col cols="4">
                    <div class="stat-box pa-2 rounded">
                      <div class="text-caption text-grey font-rajdhani">EJERCICIO</div>
                      <div class="font-weight-bold text-caption text-truncate text-white">{{ activeWorkout.exercise_name }}</div>
                    </div>
                  </v-col>
                  <v-col cols="4">
                    <div class="stat-box pa-2 rounded">
                      <div class="text-caption text-grey font-rajdhani">SERIES x REPS</div>
                      <div class="font-weight-bold text-caption text-white">{{ activeWorkout.sets }} x {{ activeWorkout.reps }}</div>
                    </div>
                  </v-col>
                  <v-col cols="4">
                    <div class="stat-box pa-2 rounded">
                      <div class="text-caption text-grey font-rajdhani">VOLUMEN</div>
                      <div class="font-weight-black text-caption text-warning">{{ activeWorkout.total_volume }} reps</div>
                    </div>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>

            <!-- Tarjeta de Bienvenida del Coach cuando aún no hay sesión seleccionada -->
            <v-card
              v-else
              class="elevation-8 rounded-lg card-terminal mb-4 border-goku"
              color="surface"
            >
              <div class="pa-4 d-flex align-center justify-space-between border-b bg-goku-header">
                <div class="d-flex align-center">
                  <v-avatar size="46" class="mr-3 elevation-4 border" color="#FF6F00">
                    <v-icon size="28" color="white">mdi-emoticon-happy-outline</v-icon>
                  </v-avatar>
                  <div>
                    <div class="text-caption text-grey-lighten-2 font-rajdhani">SALA DE ENTRENAMIENTO</div>
                    <div class="font-orbitron font-weight-black text-subtitle-1 text-white">
                      COACH GOKU ACTIVO
                    </div>
                  </div>
                </div>
                <v-chip color="accent" variant="flat" size="small" class="font-weight-black font-orbitron">
                  GRAVEDAD LISTA
                </v-chip>
              </div>
              <v-card-text class="pa-4">
                <div class="quote-container pa-3 rounded mb-3">
                  <v-icon size="20" color="primary" class="mr-1">mdi-format-quote-open</v-icon>
                  <p class="coach-quote text-body-2 font-italic text-white d-inline">
                    ¡Hola! Soy Goku. ¡La cámara de gravedad aumentada está al 100G! Elige tu ejercicio de calistenia, define tus series y repeticiones, y pulsa 'REGISTRAR KI'. ¡Vegeta y yo mediremos tu nivel de pelea!
                  </p>
                </div>
                <div class="text-center pa-2 rounded stat-box">
                  <span class="text-caption font-rajdhani text-grey-lighten-1">
                    Selecciona cualquier sesión del historial para analizar su sobrecarga progresiva.
                  </span>
                </div>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- PANEL DERECHO: PESTAÑAS (HISTORIAL, RADAR ANALÍTICO, CHAT RAG) -->
          <v-col cols="12" lg="8" md="7">
            <v-card class="elevation-8 rounded-lg card-terminal border-secondary" color="surface">
              <!-- NAVEGACIÓN DE PESTAÑAS -->
              <v-tabs
                v-model="activeTab"
                bg-color="#151A2B"
                color="primary"
                slider-color="primary"
                grow
                class="border-b"
              >
                <v-tab value="history" class="font-orbitron font-weight-bold text-caption text-sm-button">
                  <v-icon start size="small">mdi-history</v-icon>
                  Historial de Poder
                </v-tab>
                <v-tab value="insights" class="font-orbitron font-weight-bold text-caption text-sm-button">
                  <v-icon start size="small">mdi-radar</v-icon>
                  Radar de Tendencias &amp; Predicciones
                </v-tab>
                <v-tab value="chat" class="font-orbitron font-weight-bold text-caption text-sm-button">
                  <v-icon start size="small">mdi-chat-processing-outline</v-icon>
                  Comunicador Capsule Corp
                </v-tab>
              </v-tabs>

              <v-window v-model="activeTab">
                <!-- ================= TAB 1: HISTORIAL DE PODER ================= -->
                <v-window-item value="history">
                  <div class="pa-4 border-b d-flex align-center justify-space-between bg-surface-variant">
                    <div>
                      <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                        REGISTRO DE SESIONES DE GRAVEDAD
                      </div>
                      <div class="text-caption text-grey font-rajdhani">
                        Últimos entrenamientos registrados en Capsule Corp
                      </div>
                    </div>
                    <v-btn
                      icon="mdi-refresh"
                      variant="text"
                      size="small"
                      color="primary"
                      @click="fetchWorkouts"
                      :loading="loadingWorkouts"
                      title="Actualizar Historial"
                    ></v-btn>
                  </div>

                  <div class="pa-3">
                    <!-- Estado Vacío -->
                    <div v-if="(workouts || []).length === 0 && !loadingWorkouts" class="text-center py-8 text-grey">
                      <v-icon size="48" class="mb-2 text-grey-darken-1">mdi-clipboard-text-clock-outline</v-icon>
                      <div class="font-orbitron text-subtitle-1">No hay entrenamientos registrados aún</div>
                      <div class="text-caption font-rajdhani">Registra tu primer ejercicio con el formulario para activar el rastreador.</div>
                    </div>

                    <!-- Indicador de Carga -->
                    <div v-if="loadingWorkouts" class="text-center py-8">
                      <v-progress-circular indeterminate color="primary" size="48"></v-progress-circular>
                      <div class="mt-2 text-caption font-orbitron text-grey">Cargando registros...</div>
                    </div>

                    <!-- Lista de Tarjetas de Historial -->
                    <div v-else class="workout-history-list">
                      <v-card
                        v-for="item in workouts"
                        :key="item.id"
                        class="mb-3 rounded-lg history-card border"
                        :class="item.id === activeWorkout?.id ? 'active-history-card' : ''"
                        color="#182032"
                        variant="flat"
                        @click="activeWorkout = item"
                      >
                        <div class="pa-3">
                          <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-2">
                            <div class="d-flex align-center">
                              <v-avatar size="32" class="mr-2" :color="item.coach_name === 'Goku' ? 'primary' : 'secondary'">
                                <v-icon size="18" color="white">
                                  {{ item.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                                </v-icon>
                              </v-avatar>
                              <div>
                                <span class="font-orbitron font-weight-bold text-white text-subtitle-2 mr-2">
                                  {{ item.exercise_name }}
                                </span>
                                <v-chip size="x-small" color="secondary" variant="outlined" class="font-rajdhani">
                                  {{ item.muscle_group }}
                                </v-chip>
                              </div>
                            </div>

                            <div class="d-flex align-center gap-2">
                              <!-- Badge Coach -->
                              <v-chip
                                :color="item.coach_name === 'Goku' ? 'primary' : 'secondary'"
                                size="x-small"
                                variant="flat"
                                class="font-orbitron font-weight-bold"
                              >
                                Coach {{ item.coach_name }}
                              </v-chip>
                              <!-- Fecha -->
                              <span class="text-caption text-grey font-rajdhani ml-2">
                                {{ formatDate(item.created_at) }}
                              </span>
                            </div>
                          </div>

                          <!-- Fila de Datos: Series, Reps, Volumen y Diff -->
                          <div class="d-flex align-center justify-space-between pa-2 rounded bg-surface-variant flex-wrap">
                            <div class="d-flex align-center gap-3">
                              <span class="font-rajdhani text-caption text-grey-lighten-1">
                                Series x Reps: <strong class="text-white">{{ item.sets }} x {{ item.reps }}</strong>
                              </span>
                              <span class="font-orbitron text-caption text-grey-lighten-1">
                                Vol: <strong class="text-warning">{{ item.total_volume }} reps</strong>
                              </span>
                            </div>

                            <!-- Variación de Volumen (Diff) -->
                            <div>
                              <v-chip
                                v-if="item.volume_diff > 0"
                                color="accent"
                                size="x-small"
                                variant="flat"
                                class="font-weight-black font-orbitron"
                              >
                                Diff: +{{ item.volume_diff }} reps
                              </v-chip>
                              <v-chip
                                v-else-if="item.volume_diff < 0"
                                color="error"
                                size="x-small"
                                variant="flat"
                                class="font-weight-black font-orbitron"
                              >
                                Diff: {{ item.volume_diff }} reps
                              </v-chip>
                              <v-chip
                                v-else
                                color="secondary"
                                size="x-small"
                                variant="outlined"
                                class="font-weight-bold font-orbitron"
                              >
                                Diff: 0 (Base)
                              </v-chip>
                            </div>
                          </div>

                          <!-- Mensaje del Coach -->
                          <div class="mt-2 text-caption font-rajdhani text-grey-lighten-2 pl-2 border-left-accent">
                            <span class="font-weight-bold" :class="item.coach_name === 'Goku' ? 'text-primary' : 'text-info'">
                              {{ item.coach_name }}:
                            </span>
                            {{ item.coach_message }}
                          </div>
                        </div>
                      </v-card>
                    </div>
                  </div>
                </v-window-item>

                <!-- ================= TAB 2: RADAR DE TENDENCIAS & PREDICCIONES ================= -->
                <v-window-item value="insights">
                  <div class="pa-4 border-b d-flex align-center justify-space-between bg-surface-variant">
                    <div>
                      <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                        RADAR DE TENDENCIAS &amp; PREDICCIONES RAG
                      </div>
                      <div class="text-caption text-grey font-rajdhani">
                        Análisis analítico de sobrecarga progresiva y proyecciones biométricas
                      </div>
                    </div>
                    <v-btn
                      icon="mdi-refresh"
                      variant="text"
                      size="small"
                      color="primary"
                      @click="fetchInsights"
                      :loading="loadingInsights"
                      title="Refrescar Insights"
                    ></v-btn>
                  </div>

                  <div class="pa-4">
                    <!-- Indicador de Carga -->
                    <div v-if="loadingInsights" class="text-center py-8">
                      <v-progress-circular indeterminate color="primary" size="48"></v-progress-circular>
                      <div class="mt-2 text-caption font-orbitron text-grey">Analizando patrones y consultando RAG...</div>
                    </div>

                    <!-- Estado Vacío -->
                    <div v-else-if="(insights || []).length === 0" class="text-center py-8 text-grey">
                      <v-icon size="48" class="mb-2 text-grey-darken-1">mdi-radar</v-icon>
                      <div class="font-orbitron text-subtitle-1">No hay datos de análisis disponibles</div>
                    </div>

                    <!-- Grilla de Tarjetas de Métricas e Insights -->
                    <v-row v-else dense>
                      <v-col v-for="item in insights" :key="item.exercise_id" cols="12" class="mb-3">
                        <v-card
                          class="insight-card rounded-lg border elevation-4"
                          :style="{ borderLeft: `5px solid ${getStatusColor(item.status)} !important` }"
                          color="#161E2E"
                        >
                          <div class="pa-4">
                            <!-- Cabecera del Insight -->
                            <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-3">
                              <div class="d-flex align-center">
                                <v-icon :color="getStatusColor(item.status)" class="mr-2" size="26">
                                  {{ getStatusIcon(item.status) }}
                                </v-icon>
                                <div>
                                  <div class="font-orbitron font-weight-bold text-subtitle-1 text-white">
                                    {{ item.exercise_name }}
                                  </div>
                                  <div class="text-caption text-grey font-rajdhani">
                                    {{ item.total_sessions }} sesiones analizadas &bull; Tendencia: {{ item.volume_trend }}
                                  </div>
                                </div>
                              </div>

                              <!-- Badge de Estado Destacado con Colores Dragon Ball -->
                              <v-chip
                                :color="getStatusColor(item.status)"
                                variant="flat"
                                size="small"
                                class="font-orbitron font-weight-black"
                              >
                                {{ item.status }}
                              </v-chip>
                            </div>

                            <!-- Indicadores Numéricos Clave -->
                            <v-row dense class="text-center my-2">
                              <v-col cols="4">
                                <div class="stat-box pa-2 rounded">
                                  <div class="text-caption text-grey font-rajdhani">VOLUMEN PROMEDIO</div>
                                  <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                                    {{ item.average_volume }} reps
                                  </div>
                                </div>
                              </v-col>
                              <v-col cols="4">
                                <div class="stat-box pa-2 rounded">
                                  <div class="text-caption text-grey font-rajdhani">CRECIMIENTO SEMANAL</div>
                                  <div
                                    class="font-orbitron font-weight-black text-subtitle-2"
                                    :class="item.weekly_growth_rate > 0 ? 'text-accent' : (item.weekly_growth_rate < 0 ? 'text-error' : 'text-grey')"
                                  >
                                    {{ item.weekly_growth_rate > 0 ? `+${item.weekly_growth_rate}%` : `${item.weekly_growth_rate}%` }}
                                  </div>
                                </div>
                              </v-col>
                              <v-col cols="4">
                                <div class="stat-box pa-2 rounded highlight-gold">
                                  <div class="text-caption text-warning font-rajdhani font-weight-bold">VOLUMEN PREDICHO</div>
                                  <div class="font-orbitron font-weight-black text-subtitle-2 text-warning">
                                    {{ item.total_sessions === 0 ? 'Pendiente' : `${item.predicted_next_volume} reps` }}
                                  </div>
                                </div>
                              </v-col>
                            </v-row>

                            <!-- Consejo y Predicción del Coach -->
                            <div class="pa-3 rounded mt-3 coach-prediction-box">
                              <div class="d-flex align-center mb-1">
                                <v-avatar size="24" class="mr-2" :color="item.coach_name === 'Goku' ? 'primary' : 'secondary'">
                                  <v-icon size="14" color="white">
                                    {{ item.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                                  </v-icon>
                                </v-avatar>
                                <span class="font-orbitron text-caption font-weight-bold" :class="item.coach_name === 'Goku' ? 'text-primary' : 'text-info'">
                                  Coach {{ item.coach_name }}:
                                </span>
                              </div>
                              <p class="text-body-2 font-rajdhani text-grey-lighten-1 mb-2 font-italic">
                                "{{ item.coach_prediction }}"
                              </p>
                              <div class="recommended-action-box pa-2 rounded text-caption font-rajdhani text-grey-lighten-2">
                                <strong class="text-accent">Acción sugerida:</strong> {{ item.recommended_action }}
                              </div>
                            </div>

                            <!-- Fuentes Consultadas RAG -->
                            <div v-if="item.knowledge_sources && item.knowledge_sources.length > 0" class="mt-3 d-flex align-center flex-wrap gap-1">
                              <span class="text-caption text-grey font-rajdhani mr-1">Fuentes RAG:</span>
                              <v-chip
                                v-for="source in item.knowledge_sources"
                                :key="source"
                                size="x-small"
                                color="info"
                                variant="outlined"
                                class="font-rajdhani mr-1"
                                prepend-icon="mdi-book-open-outline"
                              >
                                {{ source }}
                              </v-chip>
                            </div>
                          </div>
                        </v-card>
                      </v-col>
                    </v-row>
                  </div>
                </v-window-item>

                <!-- ================= TAB 3: COMUNICADOR CAPSULE CORP (CHAT RAG) ================= -->
                <v-window-item value="chat">
                  <div class="pa-4 border-b d-flex align-center justify-space-between bg-surface-variant">
                    <div>
                      <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                        COMUNICADOR HOLOGRÁFICO CAPSULE CORP
                      </div>
                      <div class="text-caption text-grey font-rajdhani">
                        Consulta a Coach Goku o Coach Vegeta con sustento en la base de conocimiento
                      </div>
                    </div>
                    <v-btn
                      variant="text"
                      size="small"
                      color="grey-lighten-1"
                      prepend-icon="mdi-delete-sweep-outline"
                      @click="clearChat"
                      title="Reiniciar Conversación"
                    >
                      Limpiar
                    </v-btn>
                  </div>

                  <div class="pa-4">
                    <!-- Preguntas Rápidas Sugeridas -->
                    <div class="mb-3">
                      <div class="text-caption text-grey font-rajdhani mb-2 font-weight-bold">
                        PREGUNTAS SUGERIDAS:
                      </div>
                      <div class="d-flex flex-wrap gap-2">
                        <v-chip
                          v-for="(sug, index) in suggestedQuestions"
                          :key="index"
                          size="small"
                          color="primary"
                          variant="outlined"
                          class="cursor-pointer font-rajdhani mb-1 mr-1"
                          @click="selectSuggestedQuestion(sug)"
                          :disabled="chatLoading"
                        >
                          <v-icon start size="small">mdi-lightning-bolt</v-icon>
                          {{ sug }}
                        </v-chip>
                      </div>
                    </div>

                    <!-- Contenedor del Historial de Chat -->
                    <div class="chat-container pa-3 rounded-lg border mb-3" ref="chatScrollContainer">
                      <div v-for="(msg, idx) in chatMessages" :key="idx" class="mb-4">
                        <!-- Mensaje de Usuario -->
                        <div v-if="msg.sender === 'user'" class="d-flex justify-end">
                          <div class="user-bubble pa-3 rounded-lg elevation-2">
                            <div class="d-flex align-center justify-end mb-1">
                              <span class="text-caption font-rajdhani text-grey-lighten-2 mr-1">Guerrero</span>
                              <v-icon size="small" color="primary">mdi-account</v-icon>
                            </div>
                            <div class="text-body-2 font-rajdhani text-white">
                              {{ msg.text }}
                            </div>
                          </div>
                        </div>

                        <!-- Mensaje de Coach RAG (Goku / Vegeta) -->
                        <div v-else class="d-flex justify-start">
                          <div
                            class="coach-bubble pa-3 rounded-lg elevation-2"
                            :class="msg.coachName === 'Vegeta' ? 'coach-vegeta-bubble' : 'coach-goku-bubble'"
                          >
                            <div class="d-flex align-center mb-1">
                              <v-avatar size="28" class="mr-2" :color="msg.coachName === 'Vegeta' ? 'secondary' : 'primary'">
                                <v-icon size="16" color="white">
                                  {{ msg.coachName === 'Vegeta' ? 'mdi-emoticon-angry-outline' : 'mdi-emoticon-happy-outline' }}
                                </v-icon>
                              </v-avatar>
                              <span class="font-orbitron font-weight-bold text-caption" :class="msg.coachName === 'Vegeta' ? 'text-info' : 'text-primary'">
                                Coach {{ msg.coachName }}
                              </span>
                            </div>

                            <!-- Texto de la respuesta -->
                            <div class="text-body-2 font-rajdhani text-white mt-1 chat-answer-text">
                              {{ msg.text }}
                            </div>

                            <!-- Citas de Fuentes RAG -->
                            <div v-if="msg.sources && msg.sources.length > 0" class="mt-2 pt-2 border-t border-opacity-25 d-flex align-center flex-wrap gap-1">
                              <span class="text-caption text-grey font-rajdhani mr-1">Citas RAG:</span>
                              <v-chip
                                v-for="src in msg.sources"
                                :key="src"
                                size="x-small"
                                color="accent"
                                variant="tonal"
                                class="font-rajdhani mr-1"
                                prepend-icon="mdi-file-document-outline"
                              >
                                {{ src }}
                              </v-chip>
                            </div>
                          </div>
                        </div>
                      </div>

                      <!-- Animación de "Pensando" mientras espera RAG -->
                      <div v-if="chatLoading" class="d-flex justify-start">
                        <div class="coach-bubble pa-3 rounded-lg border d-flex align-center">
                          <v-progress-circular indeterminate size="18" width="2" color="primary" class="mr-2"></v-progress-circular>
                          <span class="text-caption font-rajdhani text-grey-lighten-1">Consultando base de conocimiento RAG...</span>
                        </div>
                      </div>
                    </div>

                    <!-- Input para Consultar -->
                    <v-form @submit.prevent="sendChatMessage">
                      <v-row dense>
                        <v-col cols="10" sm="11">
                          <v-text-field
                            v-model="chatInput"
                            placeholder="Pregunta sobre calistenia, sobrecarga, progresiones o recuperación..."
                            variant="outlined"
                            density="comfortable"
                            color="primary"
                            hide-details
                            :disabled="chatLoading"
                            prepend-inner-icon="mdi-brain"
                          ></v-text-field>
                        </v-col>
                        <v-col cols="2" sm="1">
                          <v-btn
                            type="submit"
                            color="primary"
                            block
                            height="44"
                            elevation="4"
                            :loading="chatLoading"
                            :disabled="!chatInput.trim() || chatLoading"
                          >
                            <v-icon>mdi-send</v-icon>
                          </v-btn>
                        </v-col>
                      </v-row>
                    </v-form>
                  </div>
                </v-window-item>
              </v-window>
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
import { ref, computed, onMounted, nextTick } from 'vue'
import axios from 'axios'

// Configuración de la API del Backend (Fiber v3):
// Soporta acceso servido directamente desde Go en puerto 3000, Vite dev server o proxy personalizado
const API_BASE_URL =
  import.meta.env.VITE_API_URL ||
  (window.location.port && window.location.port !== '3000'
    ? `http://${window.location.hostname || '127.0.0.1'}:3000/api`
    : '/api')

// Pestaña activa: 'history', 'insights', 'chat'
const activeTab = ref('history')

// Estado reactivo general
const exercises = ref([])
const workouts = ref([])
const insights = ref([])
const activeWorkout = ref(null)

const loadingExercises = ref(false)
const loadingWorkouts = ref(false)
const loadingInsights = ref(false)
const submitting = ref(false)

// Formulario de registro
const form = ref({
  exercise_id: null,
  sets: 3,
  reps: 10,
})

// Chat RAG
const chatInput = ref('')
const chatLoading = ref(false)
const chatScrollContainer = ref(null)

const suggestedQuestions = [
  '¿Cómo aplico sobrecarga progresiva?',
  '¿Qué hago si me estanco en dominadas?',
  '¿Cuáles son las progresiones para flexiones?',
  '¿Cómo recuperarme para evitar la fatiga muscular?',
  '¿Cuántas repeticiones debo hacer para hipertrofia?'
]

const chatMessages = ref([
  {
    sender: 'coach',
    coachName: 'Goku',
    text: '¡Hola! Bienvenido al comunicador de la Sala de Entrenamiento de Capsule Corp. Puedes consultarme a mí o a Vegeta sobre sobrecarga progresiva, mesetas, progresiones de calistenia o descanso muscular. ¡Responderemos con base en la ciencia y la doctrina Saiyajin!',
    sources: ['doctrina_saiyajin.md', 'sobrecarga_progresiva.md'],
  }
])

const snackbar = ref({
  show: false,
  text: '',
  color: 'success',
})

// Cálculo reactivo del volumen proyectado (Series * Reps)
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
    exercises.value = Array.isArray(res.data) ? res.data : []
    if (exercises.value.length > 0 && !form.value.exercise_id) {
      form.value.exercise_id = exercises.value[0].id
    }
  } catch (err) {
    showSnackbar('Error al conectar con los ejercicios del servidor', 'error')
  } finally {
    loadingExercises.value = false
  }
}

// 2. Obtener historial de entrenamientos (GET /api/workouts?limit=15)
const fetchWorkouts = async () => {
  loadingWorkouts.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/workouts?limit=15`)
    workouts.value = Array.isArray(res.data) ? res.data : []
    if (workouts.value.length > 0 && !activeWorkout.value) {
      activeWorkout.value = workouts.value[0]
    }
  } catch (err) {
    showSnackbar('Error al cargar historial de entrenamientos', 'error')
  } finally {
    loadingWorkouts.value = false
  }
}

// 3. Obtener Radar de Tendencias e Insights (GET /api/analytics/insights)
const fetchInsights = async () => {
  loadingInsights.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/analytics/insights`)
    insights.value = Array.isArray(res.data) ? res.data : []
  } catch (err) {
    showSnackbar('Error al cargar análisis de tendencias RAG', 'error')
  } finally {
    loadingInsights.value = false
  }
}

// 4. Registrar nuevo entrenamiento (POST /api/workouts)
const submitWorkout = async () => {
  const sets = Number(form.value.sets)
  const reps = Number(form.value.reps)

  if (!form.value.exercise_id || isNaN(sets) || sets <= 0 || isNaN(reps) || reps <= 0) {
    showSnackbar('Por favor complete los campos con valores numéricos mayores a cero', 'error')
    return
  }

  submitting.value = true
  try {
    const payload = {
      exercise_id: Number(form.value.exercise_id),
      sets: sets,
      reps: reps,
    }

    const res = await axios.post(`${API_BASE_URL}/workouts`, payload)
    activeWorkout.value = res.data

    showSnackbar(`¡Ki registrado! Coach ${res.data.coach_name} ha evaluado tu serie.`, 'success')

    // Refrescar en paralelo historial e insights y cambiar a pestaña de historial
    activeTab.value = 'history'
    await Promise.all([fetchWorkouts(), fetchInsights()])
  } catch (err) {
    const errorMsg = err.response?.data?.error || 'Error al conectar con el servidor backend'
    showSnackbar(errorMsg, 'error')
  } finally {
    submitting.value = false
  }
}

// 5. Chat RAG: Enviar consulta al Coach (POST /api/rag/ask)
const sendChatMessage = async () => {
  const query = chatInput.value.trim()
  if (!query || chatLoading.value) return

  // Agregar mensaje del usuario a la lista
  chatMessages.value.push({
    sender: 'user',
    text: query,
  })

  chatInput.value = ''
  chatLoading.value = true
  scrollToBottom()

  try {
    const res = await axios.post(`${API_BASE_URL}/rag/ask`, { question: query })
    chatMessages.value.push({
      sender: 'coach',
      coachName: res.data.coach_name || 'Goku',
      text: res.data.answer || '¡Sigue entrenando sin rendirte!',
      sources: res.data.sources || [],
    })
  } catch (err) {
    const errMsg = err.response?.data?.error || 'Error de comunicación con el motor RAG'
    chatMessages.value.push({
      sender: 'coach',
      coachName: 'Vegeta',
      text: `¡Maldición! Ocurrió una falla en el comunicador: ${errMsg}`,
      sources: [],
    })
  } finally {
    chatLoading.value = false
    scrollToBottom()
  }
}

// Seleccionar pregunta sugerida y enviarla de inmediato
const selectSuggestedQuestion = (question) => {
  chatInput.value = question
  sendChatMessage()
}

// Limpiar chat
const clearChat = () => {
  chatMessages.value = [
    {
      sender: 'coach',
      coachName: 'Goku',
      text: '¡Canal reiniciado! Pregúntame lo que desees sobre sobrecarga o calistenia.',
      sources: ['sobrecarga_progresiva.md'],
    }
  ]
}

// Auto scroll al final del chat
const scrollToBottom = () => {
  nextTick(() => {
    if (chatScrollContainer.value) {
      chatScrollContainer.value.scrollTop = chatScrollContainer.value.scrollHeight
    }
  })
}

// Helpers de Colores y Estilos para Métricas e Insights Dragon Ball
const getStatusColor = (status) => {
  switch (status) {
    case 'Sobrecarga Óptima':
      return '#00E676' // Verde Shenlong
    case 'Meseta / Estancamiento':
      return '#FFD700' // Dorado Super Saiyajin
    case 'Fatiga Detectada':
      return '#FF3D00' // Rojo Kaioken
    case 'Nivel Base Registrado':
      return '#00E5FF' // Cyan Capsule Corp
    case 'Variación Ligera':
      return '#FF9100' // Naranja intermedio
    case 'Sin Registros':
      return '#78909C' // Gris Pizarra Espacial
    default:
      return '#81D4FA'
  }
}

const getStatusIcon = (status) => {
  switch (status) {
    case 'Sobrecarga Óptima':
      return 'mdi-trending-up'
    case 'Meseta / Estancamiento':
      return 'mdi-alert-circle'
    case 'Fatiga Detectada':
      return 'mdi-heart-broken'
    case 'Nivel Base Registrado':
      return 'mdi-flag-checkered'
    case 'Variación Ligera':
      return 'mdi-swap-horizontal'
    case 'Sin Registros':
      return 'mdi-timer-sand-empty'
    default:
      return 'mdi-help-circle-outline'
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
  if (isNaN(date.getTime())) return isoString
  return date.toLocaleString('es-MX', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// Carga inicial al montar el componente
onMounted(async () => {
  await Promise.all([fetchExercises(), fetchWorkouts(), fetchInsights()])
})
</script>

<style scoped>
/* Tipografías Temáticas Dragon Ball */
.font-orbitron {
  font-family: 'Orbitron', monospace, sans-serif !important;
}

.font-rajdhani {
  font-family: 'Rajdhani', sans-serif !important;
}

.capsule-app {
  background-color: #121212 !important;
  font-family: 'Rajdhani', sans-serif;
  min-height: 100vh;
}

.max-width-container {
  max-width: 1440px;
}

/* Bordes y Estilos Terminal Capsule Corp */
.card-terminal {
  border: 1px solid rgba(255, 255, 255, 0.08);
  background-color: #1e1e2f !important;
}

.border-primary {
  border-left: 4px solid #ff6f00 !important;
}

.border-secondary {
  border-left: 4px solid #0d47a1 !important;
}

.border-gold {
  border: 2px solid #ffd700 !important;
}

.border-goku {
  border: 2px solid #ff6f00 !important;
  box-shadow: 0 0 15px rgba(255, 111, 0, 0.3) !important;
}

.border-vegeta {
  border: 2px solid #0d47a1 !important;
  box-shadow: 0 0 15px rgba(13, 71, 161, 0.35) !important;
}

.border-left-accent {
  border-left: 3px solid #00e676;
}

.btn-glow-primary {
  box-shadow: 0 0 14px rgba(255, 111, 0, 0.4) !important;
}

.bg-primary-subtle {
  background-color: rgba(255, 111, 0, 0.08);
}

.bg-goku-header {
  background: linear-gradient(90deg, #e65100 0%, #ff6f00 100%);
}

.bg-vegeta-header {
  background: linear-gradient(90deg, #0d47a1 0%, #1a237e 100%);
}

.quote-container {
  background-color: rgba(0, 0, 0, 0.3);
  border-left: 3px solid #00e676;
}

.coach-quote {
  line-height: 1.5;
}

.stat-box {
  background-color: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.06);
}

.highlight-gold {
  border-color: rgba(255, 215, 0, 0.35) !important;
  background-color: rgba(255, 215, 0, 0.05) !important;
}

/* Lista del Historial */
.workout-history-list {
  max-height: 600px;
  overflow-y: auto;
}

.history-card {
  transition: all 0.2s ease-in-out;
  cursor: pointer;
  border: 1px solid rgba(255, 255, 255, 0.08) !important;
}

.history-card:hover {
  transform: translateY(-2px);
  border-color: #ff6f00 !important;
  box-shadow: 0 4px 12px rgba(255, 111, 0, 0.15);
}

.active-history-card {
  border-color: #00e676 !important;
  background-color: #1a263c !important;
}

/* Radar e Insights */
.insight-card {
  transition: transform 0.2s ease;
}

.insight-card:hover {
  transform: translateY(-2px);
}

.coach-prediction-box {
  background-color: rgba(0, 0, 0, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.05);
}

.recommended-action-box {
  background-color: rgba(0, 230, 118, 0.08);
  border-left: 3px solid #00e676;
}

/* Chat RAG Comunicador */
.chat-container {
  height: 380px;
  overflow-y: auto;
  background-color: #121622;
  border-color: rgba(255, 255, 255, 0.08) !important;
}

.user-bubble {
  background: #1e293b;
  border-left: 3px solid #ff6f00;
  max-width: 80%;
}

.coach-bubble {
  background: #172033;
  max-width: 85%;
}

.coach-goku-bubble {
  border-left: 3px solid #ff6f00;
}

.coach-vegeta-bubble {
  border-left: 3px solid #0d47a1;
}

.chat-answer-text {
  line-height: 1.5;
  white-space: pre-wrap;
}
</style>
