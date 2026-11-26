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
            SISTEMA BIOMÉTRICO DE GRAVEDAD AUMENTADA &amp; CHECK-IN DIARIO RAG
          </div>
        </div>
      </div>

      <v-spacer></v-spacer>

      <!-- Indicadores de Telemetría Dragon Ball -->
      <div class="d-none d-md-flex align-center">
        <v-chip color="secondary" variant="flat" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-calendar-check">
          Sesiones Diarias
        </v-chip>
        <v-chip color="accent" variant="outlined" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-brain">
          RAG Vectorial
        </v-chip>
        <v-chip color="primary" variant="tonal" size="small" class="mr-2 font-weight-bold" prepend-icon="mdi-account-supervisor">
          Goku &amp; Vegeta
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
          <!-- ================= PANEL IZQUIERDO: CHECK-IN DIARIO & EVALUACIÓN DEL COACH ================= -->
          <v-col cols="12" lg="5" md="6" class="pr-md-3">
            <!-- 1. FORMULARIO DE CHECK-IN DIARIO (MULTI-EJERCICIO POR FECHA) -->
            <v-card class="elevation-8 rounded-lg mb-4 card-terminal border-primary" color="surface">
              <v-card-item class="bg-primary-subtle py-3 border-b">
                <template v-slot:prepend>
                  <v-icon color="primary" class="mr-2" size="26">mdi-calendar-check</v-icon>
                </template>
                <v-card-title class="font-orbitron text-subtitle-1 font-weight-bold text-primary">
                  CHECK-IN DIARIO DE ENTRENAMIENTO
                </v-card-title>
                <v-card-subtitle class="font-rajdhani text-caption text-grey-lighten-1">
                  Registra la rutina completa de tu jornada en la cámara de gravedad
                </v-card-subtitle>
              </v-card-item>

              <v-card-text class="pa-4 pa-sm-5">
                <v-form @submit.prevent="submitDailyCheckin" ref="checkinForm">
                  <!-- Fecha de la Sesión -->
                  <v-row dense class="mb-2">
                    <v-col cols="12">
                      <v-text-field
                        v-model="sessionDate"
                        label="Fecha de la Jornada"
                        type="date"
                        variant="outlined"
                        density="comfortable"
                        color="primary"
                        prepend-inner-icon="mdi-calendar"
                        hint="Selecciona la fecha de hoy o de días previos para registrar tu progreso"
                        persistent-hint
                      ></v-text-field>
                    </v-col>
                  </v-row>

                  <!-- Lista Dinámica de Ejercicios del Día -->
                  <div class="mb-3">
                    <div class="d-flex align-center justify-space-between mb-2">
                      <span class="font-orbitron text-caption font-weight-bold text-white">
                        EJERCICIOS COMPLETADOS EN EL DÍA:
                      </span>
                      <v-chip size="x-small" color="primary" variant="tonal" class="font-orbitron font-weight-bold">
                        {{ exerciseRows.length }} Ejercicio{{ exerciseRows.length > 1 ? 's' : '' }}
                      </v-chip>
                    </div>

                    <!-- Fila por cada ejercicio -->
                    <div
                      v-for="(row, index) in exerciseRows"
                      :key="index"
                      class="exercise-row pa-3 mb-2 rounded border bg-surface-variant"
                    >
                      <div class="d-flex align-center justify-space-between mb-2">
                        <span class="text-caption font-rajdhani font-weight-bold text-primary">
                          #{{ index + 1 }} Ejercicio
                        </span>
                        <v-btn
                          v-if="exerciseRows.length > 1"
                          icon="mdi-close"
                          size="x-small"
                          variant="text"
                          color="error"
                          @click="removeExerciseRow(index)"
                          title="Eliminar de la sesión"
                        ></v-btn>
                      </div>

                      <v-row dense>
                        <!-- Selector de Ejercicio -->
                        <v-col cols="12" sm="6">
                          <v-select
                            v-model="row.exercise_id"
                            :items="exercises"
                            item-title="name"
                            item-value="id"
                            label="Ejercicio"
                            variant="outlined"
                            density="compact"
                            color="primary"
                            hide-details
                          >
                            <template v-slot:item="{ props, item }">
                              <v-list-item v-bind="props" :subtitle="item.raw.muscle_group"></v-list-item>
                            </template>
                          </v-select>
                        </v-col>

                        <!-- Series -->
                        <v-col cols="6" sm="3">
                          <v-text-field
                            v-model.number="row.sets"
                            label="Series"
                            type="number"
                            min="1"
                            variant="outlined"
                            density="compact"
                            color="primary"
                            hide-details
                          ></v-text-field>
                        </v-col>

                        <!-- Repeticiones -->
                        <v-col cols="6" sm="3">
                          <v-text-field
                            v-model.number="row.reps"
                            label="Reps"
                            type="number"
                            min="1"
                            variant="outlined"
                            density="compact"
                            color="primary"
                            hide-details
                          ></v-text-field>
                        </v-col>
                      </v-row>
                    </div>

                    <!-- Botón para Agregar Otro Ejercicio -->
                    <v-btn
                      variant="tonal"
                      color="primary"
                      size="small"
                      block
                      prepend-icon="mdi-plus"
                      class="font-orbitron font-weight-bold my-2"
                      @click="addExerciseRow"
                      :disabled="exerciseRows.length >= 10"
                    >
                      Agregar Otro Ejercicio al Día
                    </v-btn>
                  </div>

                  <!-- Notas del Atleta (Opcional) -->
                  <v-text-field
                    v-model="sessionNotes"
                    label="Notas de la Jornada (Opcional)"
                    placeholder="Ej: Gran bombeo en bíceps, sentí fatiga en última serie..."
                    variant="outlined"
                    density="compact"
                    color="primary"
                    prepend-inner-icon="mdi-notebook-outline"
                    class="mb-3"
                    hide-details
                  ></v-text-field>

                  <!-- Telemetría en Vivo del Ki Diario -->
                  <div class="pa-3 rounded mb-4 bg-surface-variant border d-flex align-center justify-space-between">
                    <div>
                      <div class="text-caption text-grey font-rajdhani">KI TOTAL ACUMULADO DEL DÍA</div>
                      <div class="text-h6 font-orbitron font-weight-black text-warning">
                        {{ computedDailyVolume }} <span class="text-caption font-rajdhani text-grey-lighten-1">reps en total</span>
                      </div>
                    </div>
                    <v-icon size="36" color="warning" class="animate-pulse">mdi-lightning-bolt</v-icon>
                  </div>

                  <!-- Botón de Envío del Check-in -->
                  <v-btn
                    type="submit"
                    color="primary"
                    size="large"
                    block
                    elevation="6"
                    class="font-orbitron font-weight-black tracking-wider text-subtitle-2 btn-glow-primary"
                    :loading="submitting"
                    :disabled="submitting || computedDailyVolume <= 0"
                  >
                    <v-icon start size="20">mdi-check-decagram</v-icon>
                    COMPLETAR CHECK-IN DEL DÍA
                  </v-btn>
                </v-form>
              </v-card-text>
            </v-card>

            <!-- 2. TARJETA DE EVALUACIÓN HOLÍSTICA DEL COACH PARA LA SESIÓN ACTIVA -->
            <v-card
              v-if="activeSession"
              class="elevation-8 rounded-lg card-terminal border mb-4"
              :class="activeSession.coach_name === 'Goku' ? 'border-goku' : 'border-vegeta'"
              color="surface"
            >
              <!-- Cabecera del Coach -->
              <div
                class="pa-4 d-flex align-center justify-space-between border-b"
                :class="activeSession.coach_name === 'Goku' ? 'bg-goku-header' : 'bg-vegeta-header'"
              >
                <div class="d-flex align-center">
                  <v-avatar size="46" class="mr-3 elevation-4 border" :color="activeSession.coach_name === 'Goku' ? '#FF6F00' : '#0D47A1'">
                    <v-icon size="28" color="white">
                      {{ activeSession.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                    </v-icon>
                  </v-avatar>
                  <div>
                    <div class="text-caption text-grey-lighten-2 font-rajdhani">
                      DIAGNÓSTICO DEL COACH &bull; {{ activeSession.session_date }}
                    </div>
                    <div class="font-orbitron font-weight-black text-subtitle-1 text-white">
                      COACH {{ activeSession.coach_name.toUpperCase() }}
                    </div>
                  </div>
                </div>

                <!-- Variación de Ki Diario (vs Día Previo) -->
                <v-chip
                  :color="activeSession.volume_diff > 0 ? 'accent' : (activeSession.volume_diff < 0 ? 'error' : 'secondary')"
                  variant="flat"
                  size="small"
                  class="font-weight-black font-orbitron"
                >
                  {{ activeSession.volume_diff > 0 ? `+${activeSession.volume_diff} REPS` : (activeSession.volume_diff < 0 ? `${activeSession.volume_diff} REPS` : 'KI BASE') }}
                </v-chip>
              </div>

              <!-- Mensaje y Análisis Holístico -->
              <v-card-text class="pa-4">
                <!-- Badge de Balance Muscular de la Jornada -->
                <div class="d-flex align-center justify-space-between mb-3">
                  <span class="text-caption font-rajdhani text-grey">BALANCE MUSCULAR:</span>
                  <v-chip size="small" color="info" variant="flat" class="font-orbitron font-weight-bold">
                    <v-icon start size="small">mdi-scale-balance</v-icon>
                    {{ activeSession.balance_status }}
                  </v-chip>
                </div>

                <!-- Cita del Coach -->
                <div class="quote-container pa-3 rounded mb-3">
                  <v-icon size="20" :color="activeSession.coach_name === 'Goku' ? 'primary' : 'info'" class="mr-1">mdi-format-quote-open</v-icon>
                  <p class="coach-quote text-body-2 font-italic text-white d-inline">
                    {{ activeSession.coach_feedback }}
                  </p>
                </div>

                <!-- Desglose de Ejercicios del Día -->
                <div class="mt-3">
                  <div class="text-caption font-rajdhani text-grey-lighten-1 font-weight-bold mb-1">
                    DESGLOSE DE EJERCICIOS DEL DÍA:
                  </div>
                  <v-table density="compact" class="bg-surface-variant rounded">
                    <thead>
                      <tr>
                        <th class="text-left font-rajdhani text-caption">Ejercicio</th>
                        <th class="text-center font-rajdhani text-caption">Series x Reps</th>
                        <th class="text-right font-rajdhani text-caption">Volumen</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="ex in activeSession.exercises" :key="ex.exercise_id">
                        <td class="font-weight-bold text-caption text-white">{{ ex.exercise_name }}</td>
                        <td class="text-center text-caption text-grey-lighten-1">{{ ex.sets }} x {{ ex.reps }}</td>
                        <td class="text-right font-weight-bold text-caption text-warning">{{ ex.volume }} reps</td>
                      </tr>
                    </tbody>
                  </v-table>
                </div>
              </v-card-text>
            </v-card>

            <!-- Bienvenida Inicial cuando no hay sesión activa seleccionada -->
            <v-card v-else class="elevation-8 rounded-lg card-terminal border-goku mb-4" color="surface">
              <div class="pa-4 d-flex align-center justify-space-between border-b bg-goku-header">
                <div class="d-flex align-center">
                  <v-avatar size="46" class="mr-3 elevation-4 border" color="#FF6F00">
                    <v-icon size="28" color="white">mdi-emoticon-happy-outline</v-icon>
                  </v-avatar>
                  <div>
                    <div class="text-caption text-grey-lighten-2 font-rajdhani">SALA DE GRAVEDAD 100G</div>
                    <div class="font-orbitron font-weight-black text-subtitle-1 text-white">COACH GOKU LISTO</div>
                  </div>
                </div>
                <v-chip color="accent" variant="flat" size="small" class="font-weight-black font-orbitron">
                  CHECK-IN ACTIVO
                </v-chip>
              </div>
              <v-card-text class="pa-4">
                <div class="quote-container pa-3 rounded mb-2">
                  <v-icon size="20" color="primary" class="mr-1">mdi-format-quote-open</v-icon>
                  <p class="coach-quote text-body-2 font-italic text-white d-inline">
                    ¡Hola! Soy Goku. ¡Ahora puedes registrar todos los ejercicios de tu día en una sola sesión! Agrega tus dominadas, fondos o sentadillas, y Vegeta y yo evaluaremos tu volumen diario, tu balance muscular y tu recuperación. ¡A entrenar!
                  </p>
                </div>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- ================= PANEL DERECHO: PESTAÑAS (HISTORIAL DIARIO, RADAR RAG, CHAT) ================= -->
          <v-col cols="12" lg="7" md="6">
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
                  <v-icon start size="small">mdi-calendar-clock</v-icon>
                  Historial por Días
                </v-tab>
                <v-tab value="insights" class="font-orbitron font-weight-bold text-caption text-sm-button">
                  <v-icon start size="small">mdi-radar</v-icon>
                  Radar de Tendencias
                </v-tab>
                <v-tab value="chat" class="font-orbitron font-weight-bold text-caption text-sm-button">
                  <v-icon start size="small">mdi-chat-processing-outline</v-icon>
                  Comunicador Capsule Corp
                </v-tab>
              </v-tabs>

              <v-window v-model="activeTab">
                <!-- ================= TAB 1: HISTORIAL DE SESIONES POR DÍA ================= -->
                <v-window-item value="history">
                  <div class="pa-4 border-b d-flex align-center justify-space-between bg-surface-variant">
                    <div>
                      <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                        CRONOLOGÍA DE JORNADAS DE GRAVEDAD
                      </div>
                      <div class="text-caption text-grey font-rajdhani">
                        Tus check-ins diarios seccionados por fecha con desglose de ejercicios
                      </div>
                    </div>
                    <v-btn
                      icon="mdi-refresh"
                      variant="text"
                      size="small"
                      color="primary"
                      @click="fetchSessionsHistory"
                      :loading="loadingSessions"
                      title="Actualizar Historial"
                    ></v-btn>
                  </div>

                  <div class="pa-3">
                    <!-- Estado Vacío -->
                    <div v-if="(sessions || []).length === 0 && !loadingSessions" class="text-center py-8 text-grey">
                      <v-icon size="48" class="mb-2 text-grey-darken-1">mdi-calendar-blank-outline</v-icon>
                      <div class="font-orbitron text-subtitle-1">No hay check-ins diarios registrados aún</div>
                      <div class="text-caption font-rajdhani">Completa tu primer check-in del día a la izquierda para iniciar tu registro saiyajin.</div>
                    </div>

                    <!-- Indicador de Carga -->
                    <div v-if="loadingSessions" class="text-center py-8">
                      <v-progress-circular indeterminate color="primary" size="48"></v-progress-circular>
                      <div class="mt-2 text-caption font-orbitron text-grey">Cargando jornadas diarias...</div>
                    </div>

                    <!-- Lista de Tarjetas Diarias -->
                    <div v-else class="daily-sessions-list">
                      <v-card
                        v-for="s in sessions"
                        :key="s.id"
                        class="mb-3 rounded-lg daily-session-card border"
                        :class="s.id === activeSession?.id ? 'active-history-card' : ''"
                        color="#182032"
                        variant="flat"
                        @click="activeSession = s"
                      >
                        <div class="pa-3">
                          <!-- Cabecera de la Tarjeta del Día -->
                          <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-2">
                            <div class="d-flex align-center">
                              <v-avatar size="34" class="mr-2" :color="s.coach_name === 'Goku' ? 'primary' : 'secondary'">
                                <v-icon size="20" color="white">
                                  {{ s.coach_name === 'Goku' ? 'mdi-emoticon-happy-outline' : 'mdi-emoticon-angry-outline' }}
                                </v-icon>
                              </v-avatar>
                              <div>
                                <span class="font-orbitron font-weight-bold text-white text-subtitle-2 mr-2">
                                  📅 {{ formatSessionDate(s.session_date) }}
                                </span>
                                <v-chip size="x-small" color="info" variant="outlined" class="font-orbitron">
                                  {{ s.balance_status }}
                                </v-chip>
                              </div>
                            </div>

                            <div class="d-flex align-center gap-2">
                              <!-- Badge Coach -->
                              <v-chip
                                :color="s.coach_name === 'Goku' ? 'primary' : 'secondary'"
                                size="x-small"
                                variant="flat"
                                class="font-orbitron font-weight-bold"
                              >
                                Coach {{ s.coach_name }}
                              </v-chip>
                            </div>
                          </div>

                          <!-- Resumen de Ki del Día -->
                          <div class="d-flex align-center justify-space-between pa-2 rounded bg-surface-variant flex-wrap mb-2">
                            <div class="d-flex align-center gap-3">
                              <span class="font-orbitron text-caption text-grey-lighten-1">
                                Ki Total: <strong class="text-warning">{{ s.total_volume }} reps</strong>
                              </span>
                              <span class="font-rajdhani text-caption text-grey-lighten-1">
                                ({{ s.exercises.length }} ejercicio{{ s.exercises.length > 1 ? 's' : '' }})
                              </span>
                            </div>

                            <!-- Variación vs Día Previo -->
                            <div>
                              <v-chip
                                v-if="s.volume_diff > 0"
                                color="accent"
                                size="x-small"
                                variant="flat"
                                class="font-weight-black font-orbitron"
                              >
                                Diff: +{{ s.volume_diff }} reps
                              </v-chip>
                              <v-chip
                                v-else-if="s.volume_diff < 0"
                                color="error"
                                size="x-small"
                                variant="flat"
                                class="font-weight-black font-orbitron"
                              >
                                Diff: {{ s.volume_diff }} reps
                              </v-chip>
                              <v-chip
                                v-else
                                color="secondary"
                                size="x-small"
                                variant="outlined"
                                class="font-weight-bold font-orbitron"
                              >
                                Diff: Base
                              </v-chip>
                            </div>
                          </div>

                          <!-- Chips de Ejercicios del Día -->
                          <div class="d-flex align-center flex-wrap gap-1 mb-2">
                            <v-chip
                              v-for="ex in s.exercises"
                              :key="ex.exercise_id"
                              size="x-small"
                              variant="tonal"
                              color="grey-lighten-2"
                              class="font-rajdhani mr-1 mb-1"
                            >
                              <strong>{{ ex.exercise_name }}</strong>: {{ ex.sets }}x{{ ex.reps }} ({{ ex.volume }})
                            </v-chip>
                          </div>

                          <!-- Mensaje del Coach -->
                          <div class="text-caption font-rajdhani text-grey-lighten-2 pl-2 border-left-accent">
                            <span class="font-weight-bold" :class="s.coach_name === 'Goku' ? 'text-primary' : 'text-info'">
                              {{ s.coach_name }}:
                            </span>
                            {{ s.coach_feedback }}
                          </div>
                        </div>
                      </v-card>
                    </div>
                  </div>
                </v-window-item>

                <!-- ================= TAB 2: RADAR DE TENDENCIAS & PREDICCIONES RAG ================= -->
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
                    <div v-if="loadingInsights" class="text-center py-8">
                      <v-progress-circular indeterminate color="primary" size="48"></v-progress-circular>
                      <div class="mt-2 text-caption font-orbitron text-grey">Analizando patrones y consultando RAG...</div>
                    </div>

                    <div v-else-if="(insights || []).length === 0" class="text-center py-8 text-grey">
                      <v-icon size="48" class="mb-2 text-grey-darken-1">mdi-radar</v-icon>
                      <div class="font-orbitron text-subtitle-1">No hay datos de análisis disponibles</div>
                    </div>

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
                                    {{ item.total_sessions }} sesiones &bull; Tendencia: {{ item.volume_trend }}
                                  </div>
                                </div>
                              </div>

                              <v-chip
                                :color="getStatusColor(item.status)"
                                variant="flat"
                                size="small"
                                class="font-orbitron font-weight-black"
                              >
                                {{ item.status }}
                              </v-chip>
                            </div>

                            <!-- Indicadores Numéricos -->
                            <v-row dense class="text-center my-2">
                              <v-col cols="4">
                                <div class="stat-box pa-2 rounded">
                                  <div class="text-caption text-grey font-rajdhani">VOLUMEN MEDIO</div>
                                  <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                                    {{ item.average_volume }} reps
                                  </div>
                                </div>
                              </v-col>
                              <v-col cols="4">
                                <div class="stat-box pa-2 rounded">
                                  <div class="text-caption text-grey font-rajdhani">CRECIMIENTO</div>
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
                                  <div class="text-caption text-warning font-rajdhani font-weight-bold">OBJETIVO SUGERIDO</div>
                                  <div class="font-orbitron font-weight-black text-subtitle-2 text-warning">
                                    {{ item.total_sessions === 0 ? 'Pendiente' : `${item.predicted_next_volume} reps` }}
                                  </div>
                                </div>
                              </v-col>
                            </v-row>

                            <!-- Consejo y Acción Sugerida -->
                            <div class="pa-3 rounded mt-3 coach-prediction-box">
                              <p class="text-body-2 font-rajdhani text-grey-lighten-1 mb-2 font-italic">
                                <strong :class="item.coach_name === 'Goku' ? 'text-primary' : 'text-info'">Coach {{ item.coach_name }}:</strong>
                                "{{ item.coach_prediction }}"
                              </p>
                              <div class="recommended-action-box pa-2 rounded text-caption font-rajdhani text-grey-lighten-2">
                                <strong class="text-accent">Recomendación técnica:</strong> {{ item.recommended_action }}
                              </div>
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
                        Consulta a Goku o Vegeta fundamentado en los manuales de entrenamiento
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

                        <!-- Mensaje del Coach RAG -->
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
                            placeholder="Pregunta sobre calistenia, descansos, sobrecarga o progresiones..."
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

const API_BASE_URL =
  import.meta.env.VITE_API_URL ||
  (window.location.port && window.location.port !== '3000'
    ? `http://${window.location.hostname || '127.0.0.1'}:3000/api`
    : '/api')

// Pestaña activa
const activeTab = ref('history')

// Estado reactivo de datos
const exercises = ref([])
const sessions = ref([])
const insights = ref([])
const activeSession = ref(null)

const loadingExercises = ref(false)
const loadingSessions = ref(false)
const loadingInsights = ref(false)
const submitting = ref(false)

// Estado del Check-in Diario
const sessionDate = ref(new Date().toISOString().substring(0, 10))
const sessionNotes = ref('')
const exerciseRows = ref([
  { exercise_id: 1, sets: 3, reps: 10 },
  { exercise_id: 2, sets: 3, reps: 10 }
])

// Chat RAG
const chatInput = ref('')
const chatLoading = ref(false)
const chatScrollContainer = ref(null)

const suggestedQuestions = [
  '¿Cómo balancear ejercicios de empuje y tirón?',
  '¿Cuántos días de descanso necesito tras una sesión intensa?',
  '¿Qué hago si me estanco en dominadas?',
  '¿Cuáles son las progresiones para fondos en paralelas?'
]

const chatMessages = ref([
  {
    sender: 'coach',
    coachName: 'Goku',
    text: '¡Hola! Bienvenido al comunicador de Capsule Corp. Puedes consultarme a mí o a Vegeta sobre sobrecarga progresiva, división de rutinas por día o recuperación. ¡Te responderemos con base en la ciencia del entrenamiento!',
    sources: ['doctrina_saiyajin.md', 'recuperacion_y_fatiga.md'],
  }
])

const snackbar = ref({
  show: false,
  text: '',
  color: 'success',
})

// Cálculo reactivo del volumen total acumulado de la jornada en vivo
const computedDailyVolume = computed(() => {
  return exerciseRows.value.reduce((total, row) => {
    const s = Number(row.sets) || 0
    const r = Number(row.reps) || 0
    return total + (s * r)
  }, 0)
})

// Métodos para la lista dinámica de ejercicios del día
const addExerciseRow = () => {
  if (exerciseRows.value.length >= 10) return
  // Por defecto sugerir el siguiente ejercicio no seleccionado si es posible
  const availableId = exercises.value.find(
    e => !exerciseRows.value.some(r => r.exercise_id === e.id)
  )?.id || 1

  exerciseRows.value.push({
    exercise_id: availableId,
    sets: 3,
    reps: 10
  })
}

const removeExerciseRow = (index) => {
  if (exerciseRows.value.length > 1) {
    exerciseRows.value.splice(index, 1)
  }
}

// 1. Obtener lista de ejercicios (GET /api/exercises)
const fetchExercises = async () => {
  loadingExercises.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/exercises`)
    exercises.value = Array.isArray(res.data) ? res.data : []
    if (exercises.value.length > 0 && exerciseRows.value.length > 0) {
      if (!exerciseRows.value[0].exercise_id) {
        exerciseRows.value[0].exercise_id = exercises.value[0].id
      }
    }
  } catch (err) {
    showSnackbar('Error al cargar ejercicios base', 'error')
  } finally {
    loadingExercises.value = false
  }
}

// 2. Obtener historial de check-ins diarios (GET /api/sessions/history)
const fetchSessionsHistory = async () => {
  loadingSessions.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/sessions/history?limit=15`)
    sessions.value = Array.isArray(res.data) ? res.data : []
    if (sessions.value.length > 0 && !activeSession.value) {
      activeSession.value = sessions.value[0]
    }
  } catch (err) {
    showSnackbar('Error al cargar historial diario de sesiones', 'error')
  } finally {
    loadingSessions.value = false
  }
}

// 3. Obtener Radar de Tendencias (GET /api/analytics/insights)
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

// 4. Enviar Check-in Diario (POST /api/sessions/checkin)
const submitDailyCheckin = async () => {
  if (!sessionDate.value) {
    showSnackbar('Selecciona una fecha para el check-in', 'error')
    return
  }

  if (exerciseRows.value.length === 0) {
    showSnackbar('Agrega al menos un ejercicio a la sesión', 'error')
    return
  }

  for (const row of exerciseRows.value) {
    if (!row.exercise_id || !row.sets || row.sets <= 0 || !row.reps || row.reps <= 0) {
      showSnackbar('Verifica que todos los ejercicios tengan series y reps mayores a 0', 'error')
      return
    }
  }

  submitting.value = true
  try {
    const payload = {
      session_date: sessionDate.value,
      notes: sessionNotes.value,
      exercises: exerciseRows.value.map(r => ({
        exercise_id: Number(r.exercise_id),
        sets: Number(r.sets),
        reps: Number(r.reps)
      }))
    }

    const res = await axios.post(`${API_BASE_URL}/sessions/checkin`, payload)
    activeSession.value = res.data

    showSnackbar(
      `¡Check-in del ${res.data.session_date} registrado! Coach ${res.data.coach_name} ha emitido su veredicto.`,
      'success'
    )

    // Cambiar a la pestaña de historial diario y refrescar
    activeTab.value = 'history'
    await Promise.all([fetchSessionsHistory(), fetchInsights()])
  } catch (err) {
    const errorMsg = err.response?.data?.error || 'Error al guardar el check-in diario'
    showSnackbar(errorMsg, 'error')
  } finally {
    submitting.value = false
  }
}

// 5. Chat RAG (POST /api/rag/ask)
const sendChatMessage = async () => {
  const query = chatInput.value.trim()
  if (!query || chatLoading.value) return

  chatMessages.value.push({ sender: 'user', text: query })
  chatInput.value = ''
  chatLoading.value = true
  scrollToBottom()

  try {
    const res = await axios.post(`${API_BASE_URL}/rag/ask`, { question: query })
    chatMessages.value.push({
      sender: 'coach',
      coachName: res.data.coach_name || 'Goku',
      text: res.data.answer || '¡Sigue entrenando con todo tu ki!',
      sources: res.data.sources || []
    })
  } catch (err) {
    const errMsg = err.response?.data?.error || 'Error de comunicación con el motor RAG'
    chatMessages.value.push({
      sender: 'coach',
      coachName: 'Vegeta',
      text: `¡Maldición! Falló el comunicador: ${errMsg}`,
      sources: []
    })
  } finally {
    chatLoading.value = false
    scrollToBottom()
  }
}

const selectSuggestedQuestion = (question) => {
  chatInput.value = question
  sendChatMessage()
}

const clearChat = () => {
  chatMessages.value = [
    {
      sender: 'coach',
      coachName: 'Goku',
      text: '¡Canal reiniciado! Pregúntame lo que gustes sobre sobrecarga o calistenia.',
      sources: ['sobrecarga_progresiva.md']
    }
  ]
}

const scrollToBottom = () => {
  nextTick(() => {
    if (chatScrollContainer.value) {
      chatScrollContainer.value.scrollTop = chatScrollContainer.value.scrollHeight
    }
  })
}

// Helpers de colores y formatos
const getStatusColor = (status) => {
  switch (status) {
    case 'Sobrecarga Óptima':
      return '#00E676'
    case 'Meseta / Estancamiento':
      return '#FFD700'
    case 'Fatiga Detectada':
      return '#FF3D00'
    case 'Nivel Base Registrado':
      return '#00E5FF'
    case 'Variación Ligera':
      return '#FF9100'
    default:
      return '#78909C'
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
    default:
      return 'mdi-flag-checkered'
  }
}

const formatSessionDate = (dateStr) => {
  if (!dateStr) return ''
  const parts = dateStr.split('-')
  if (parts.length === 3) {
    const date = new Date(parts[0], parts[1] - 1, parts[2])
    return date.toLocaleDateString('es-MX', {
      weekday: 'short',
      year: 'numeric',
      month: 'short',
      day: 'numeric'
    })
  }
  return dateStr
}

const showSnackbar = (text, color = 'success') => {
  snackbar.value.text = text
  snackbar.value.color = color
  snackbar.value.show = true
}

onMounted(async () => {
  await Promise.all([fetchExercises(), fetchSessionsHistory(), fetchInsights()])
})
</script>

<style scoped>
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

.bg-goku-header {
  background: linear-gradient(90deg, #b7410e 0%, #1e1e2f 100%) !important;
}

.bg-vegeta-header {
  background: linear-gradient(90deg, #0d47a1 0%, #1e1e2f 100%) !important;
}

.quote-container {
  background: rgba(0, 0, 0, 0.3);
  border-left: 3px solid #ff6f00;
}

.daily-session-card {
  transition: transform 0.15s ease, border-color 0.15s ease;
  cursor: pointer;
}

.daily-session-card:hover {
  transform: translateY(-2px);
  border-color: #ff6f00 !important;
}

.active-history-card {
  border: 2px solid #00e676 !important;
  background-color: #1c263c !important;
}

.chat-container {
  height: 380px;
  overflow-y: auto;
  background-color: #141724;
}

.user-bubble {
  background-color: #0d47a1;
  max-width: 80%;
}

.coach-bubble {
  max-width: 85%;
}

.coach-goku-bubble {
  background-color: #2b1f1a;
  border-left: 4px solid #ff6f00;
}

.coach-vegeta-bubble {
  background-color: #182238;
  border-left: 4px solid #00e5ff;
}

.animate-pulse {
  animation: pulse 1.8s infinite;
}

@keyframes pulse {
  0% { transform: scale(1); opacity: 0.9; }
  50% { transform: scale(1.1); opacity: 1; filter: drop-shadow(0 0 8px #ffd700); }
  100% { transform: scale(1); opacity: 0.9; }
}

/* =========================================================================
   CORRECCIÓN DE ALTO CONTRASTE Y TIPOGRAFÍA UI/UX (TEXTO BLANCO EN INPUTS)
   ========================================================================= */

/* Texto dentro de los inputs, selects y textareas */
:deep(.v-field__input),
:deep(.v-field__field input),
:deep(.v-select__selection),
:deep(.v-select__selection-text),
:deep(.v-input input),
:deep(.v-input textarea) {
  color: #FFFFFF !important;
  -webkit-text-fill-color: #FFFFFF !important;
  font-family: 'Rajdhani', sans-serif !important;
  font-weight: 700 !important;
  font-size: 1.05rem !important;
  opacity: 1 !important;
}

/* Etiquetas flotantes de los inputs */
:deep(.v-field-label),
:deep(.v-label) {
  color: #CFD8DC !important;
  -webkit-text-fill-color: #CFD8DC !important;
  font-family: 'Rajdhani', sans-serif !important;
  font-weight: 600 !important;
  font-size: 0.95rem !important;
  opacity: 0.95 !important;
}

:deep(.v-field--focused .v-field-label),
:deep(.v-field--focused .v-label) {
  color: #FF6F00 !important;
  -webkit-text-fill-color: #FF6F00 !important;
  opacity: 1 !important;
}

/* Bordes de los campos */
:deep(.v-field__outline) {
  color: rgba(255, 255, 255, 0.28) !important;
}

:deep(.v-field--focused .v-field__outline) {
  color: #FF6F00 !important;
}

/* Iconos de selects e inputs */
:deep(.v-field__append-inner .v-icon),
:deep(.v-field__prepend-inner .v-icon) {
  color: #FF6F00 !important;
  opacity: 1 !important;
}

/* Selector de fecha nativo de navegador */
:deep(input[type="date"]) {
  color: #FFFFFF !important;
  -webkit-text-fill-color: #FFFFFF !important;
  color-scheme: dark !important;
}

/* Fila de cada ejercicio en la sesión */
.exercise-row {
  background-color: #24243a !important;
  border: 1px solid rgba(255, 255, 255, 0.15) !important;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.25) !important;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.exercise-row:hover {
  border-color: rgba(255, 111, 0, 0.6) !important;
  box-shadow: 0 0 12px rgba(255, 111, 0, 0.2) !important;
}

/* Menús desplegables de v-select */
:deep(.v-list) {
  background-color: #1e1e2f !important;
}

:deep(.v-list-item) {
  color: #FFFFFF !important;
}

:deep(.v-list-item-title) {
  color: #FFFFFF !important;
  font-family: 'Rajdhani', sans-serif !important;
  font-weight: 700 !important;
  font-size: 1rem !important;
}

:deep(.v-list-item-subtitle) {
  color: #B0BEC5 !important;
  font-family: 'Rajdhani', sans-serif !important;
  font-size: 0.85rem !important;
}
</style>

<style>
/* Reglas Globales de Alto Contraste para Inputs y Selects en Dark Theme */
html, body {
  color-scheme: dark !important;
  background-color: #121212 !important;
}

.v-field__input,
.v-field input,
.v-field textarea,
.v-select__selection,
.v-select__selection-text,
input.v-field__input,
.v-input input,
.v-text-field input {
  color: #FFFFFF !important;
  -webkit-text-fill-color: #FFFFFF !important;
  font-family: 'Rajdhani', sans-serif !important;
  font-weight: 700 !important;
  opacity: 1 !important;
}

.v-field-label,
.v-label {
  color: #CFD8DC !important;
  -webkit-text-fill-color: #CFD8DC !important;
  font-family: 'Rajdhani', sans-serif !important;
  font-weight: 600 !important;
  opacity: 0.95 !important;
}

.v-field--focused .v-field-label,
.v-field--focused .v-label {
  color: #FF6F00 !important;
  -webkit-text-fill-color: #FF6F00 !important;
}

.v-field__outline {
  color: rgba(255, 255, 255, 0.28) !important;
}

.v-field--focused .v-field__outline {
  color: #FF6F00 !important;
}
</style>
