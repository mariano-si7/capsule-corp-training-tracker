<template>
  <v-app class="capsule-app">
    <!-- PANTALLA DE CARGA INICIAL DE SESIÓN -->
    <div v-if="!authReady" class="auth-loading-screen d-flex flex-column align-center justify-center">
      <img
        src="/assets/329-3298481_capsule-corp-logo-png.png"
        alt="Capsule Corp"
        class="capsule-corp-logo mb-4"
      />
      <v-progress-circular indeterminate color="primary" size="42"></v-progress-circular>
      <div class="mt-3 font-orbitron text-caption text-grey-lighten-1">
        INICIALIZANDO CÁMARA DE GRAVEDAD...
      </div>
    </div>

    <!-- PANTALLA DE LOGIN / REGISTRO (SIN SESIÓN ACTIVA) -->
    <AuthGate
      v-else-if="!currentUser"
      :api-base-url="API_BASE_URL"
      @authenticated="handleAuthenticated"
    />

    <!-- APLICACIÓN PRINCIPAL AUTENTICADA -->
    <template v-else>
      <!-- MENÚ HAMBURGUESA DESPLEGABLE (NAVEGACIÓN SECCIONADA Y COHERENTE) -->
      <v-navigation-drawer
        v-model="drawer"
        temporary
        color="#0F1422"
        width="300"
        class="capsule-drawer border-e"
      >
        <!-- Perfil del Guerrero -->
        <div class="pa-4 border-b drawer-profile-header">
          <div class="d-flex align-center mb-3">
            <v-avatar color="primary" size="44" class="mr-3 elevation-4 border-gold">
              <span class="font-orbitron font-weight-black text-subtitle-1 text-white">
                {{ warriorInitial }}
              </span>
            </v-avatar>
            <div class="overflow-hidden">
              <div class="font-orbitron font-weight-bold text-subtitle-2 text-white text-truncate">
                {{ currentUser.display_name || currentUser.username }}
              </div>
              <div class="text-caption font-rajdhani text-grey-lighten-1">
                @{{ currentUser.username }} &bull; Guerrero Z
              </div>
            </div>
          </div>
          <v-chip size="x-small" color="error" variant="flat" class="font-orbitron font-weight-bold" prepend-icon="mdi-weight-lifter">
            CÁMARA ACTIVA: 100G
          </v-chip>
        </div>

        <!-- Secciones Principales -->
        <v-list nav density="comfortable" class="pa-3">
          <div class="text-caption font-orbitron text-grey-lighten-1 px-3 mb-2">
            SECCIONES
          </div>

          <v-list-item
            v-for="item in navSections"
            :key="item.value"
            :active="activeSection === item.value"
            color="primary"
            rounded="lg"
            class="mb-2 drawer-nav-item"
            @click="selectSection(item.value)"
          >
            <template v-slot:prepend>
              <v-icon :color="activeSection === item.value ? 'primary' : 'grey-lighten-1'">
                {{ item.icon }}
              </v-icon>
            </template>
            <v-list-item-title class="font-orbitron text-caption font-weight-bold text-white">
              {{ item.title }}
            </v-list-item-title>
            <v-list-item-subtitle class="font-rajdhani text-caption text-grey-lighten-2">
              {{ item.subtitle }}
            </v-list-item-subtitle>
          </v-list-item>
        </v-list>

        <template v-slot:append>
          <div class="pa-3 border-t drawer-footer">
            <!-- Instalación rápida como PWA en Android -->
            <v-list-item
              v-if="canInstallPWA"
              rounded="lg"
              density="compact"
              class="mb-2 pwa-install-item"
              @click="installPWA"
            >
              <template v-slot:prepend>
                <v-icon size="20" color="accent">mdi-cellphone-arrow-down</v-icon>
              </template>
              <v-list-item-title class="font-orbitron text-caption font-weight-bold text-accent">
                Instalar en Android
              </v-list-item-title>
            </v-list-item>

            <!-- Utilidad discreta fuera de la vista principal -->
            <v-list-item
              rounded="lg"
              density="compact"
              class="mb-2"
              :disabled="reindexing"
              @click="reindexKnowledgeBase"
            >
              <template v-slot:prepend>
                <v-progress-circular v-if="reindexing" indeterminate size="18" width="2" color="info" class="mr-3"></v-progress-circular>
                <v-icon v-else size="20" color="info">mdi-database-sync</v-icon>
              </template>
              <v-list-item-title class="font-rajdhani text-caption font-weight-bold text-grey-lighten-1">
                Sincronizar Manuales IA
              </v-list-item-title>
            </v-list-item>

            <v-btn
              block
              color="error"
              variant="tonal"
              size="small"
              prepend-icon="mdi-logout"
              class="font-orbitron font-weight-bold text-caption"
              @click="logout"
            >
              Cerrar Sesión
            </v-btn>
          </div>
        </template>
      </v-navigation-drawer>

      <!-- BARRA SUPERIOR LIMPIA CON MENÚ HAMBURGUESA -->
      <v-app-bar flat color="#0B0F19" class="border-b px-2 px-md-4" height="68">
        <v-app-bar-nav-icon
          color="primary"
          variant="tonal"
          class="mr-2 hamburger-btn"
          aria-label="Abrir menú de navegación"
          title="Abrir menú"
          @click="drawer = !drawer"
        ></v-app-bar-nav-icon>

        <div class="d-flex align-center cursor-pointer" @click="selectSection('checkin')">
          <img
            src="/assets/329-3298481_capsule-corp-logo-png.png"
            alt="Capsule Corp Logo"
            class="capsule-corp-logo mr-3"
          />
          <div>
            <v-app-bar-title class="font-orbitron font-weight-black text-subtitle-1 text-sm-h6 tracking-wider d-flex align-center">
              <span class="text-primary">CAPSULE CORP</span>
              <span class="text-white ml-2 d-none d-sm-inline">TRAINING TRACKER</span>
            </v-app-bar-title>
            <div class="text-caption text-grey-lighten-1 font-rajdhani d-none d-sm-block">
              {{ currentSectionMeta.title }} &bull; {{ currentUser.display_name || currentUser.username }}
            </div>
          </div>
        </div>

        <v-spacer></v-spacer>

        <!-- Indicadores Conservados: Goku & Vegeta y GRAVEDAD -->
        <div class="d-flex align-center">
          <v-chip
            color="primary"
            variant="tonal"
            size="small"
            class="mr-2 font-weight-bold d-none d-sm-flex cursor-pointer"
            prepend-icon="mdi-account-supervisor"
            @click="selectSection('chat')"
          >
            Goku &amp; Vegeta
          </v-chip>
          <v-chip color="error" variant="flat" size="small" class="font-weight-black font-orbitron elevation-2 mr-2" prepend-icon="mdi-weight-lifter">
            <span class="d-none d-sm-inline">GRAVEDAD:&nbsp;</span>100G
          </v-chip>
          <v-btn
            icon
            size="small"
            variant="text"
            color="grey-lighten-1"
            title="Menú de cuenta y secciones"
            aria-label="Menú de cuenta"
            @click="drawer = !drawer"
          >
            <v-avatar color="secondary" size="32" class="border">
              <span class="font-orbitron text-caption font-weight-bold text-white">{{ warriorInitial }}</span>
            </v-avatar>
          </v-btn>
        </div>
      </v-app-bar>

      <!-- CONTENIDO PRINCIPAL ENFOCADO POR SECCIÓN -->
      <v-main class="bg-background pa-3 pa-md-6">
        <v-container fluid class="max-width-container pa-0">
          <!-- Cabecera de Contexto Limpia de la Sección Activa -->
          <div class="section-context-bar d-flex align-center justify-space-between flex-wrap gap-2 mb-5 pb-3 border-b">
            <div class="d-flex align-center">
              <v-avatar size="40" color="surface" class="mr-3 border">
                <v-icon color="primary" size="22">{{ currentSectionMeta.icon }}</v-icon>
              </v-avatar>
              <div>
                <h1 class="font-orbitron text-subtitle-1 text-sm-h6 font-weight-black text-white mb-0">
                  {{ currentSectionMeta.title }}
                </h1>
                <p class="text-caption text-sm-body-2 font-rajdhani text-grey-lighten-2 mb-0">
                  {{ currentSectionMeta.description }}
                </p>
              </div>
            </div>

            <!-- Acceso rápido amigable entre secciones sin saturar -->
            <div class="d-flex align-center gap-2">
              <v-btn
                variant="tonal"
                color="info"
                size="small"
                prepend-icon="mdi-menu"
                class="font-orbitron text-caption font-weight-bold"
                @click="drawer = true"
              >
                Secciones
              </v-btn>
            </div>
          </div>

          <!-- ===============================================================
               SECCIÓN 1: ENTRENAR HOY (CHECK-IN + VEREDICTO INMEDIATO)
               =============================================================== -->
          <v-row v-if="activeSection === 'checkin'" dense>
            <!-- Formulario de Registro del Día -->
            <v-col cols="12" lg="6" class="pr-lg-3 mb-4 mb-lg-0">
              <v-card class="elevation-8 rounded-lg card-terminal border-primary" color="surface">
                <v-card-item class="bg-primary-subtle py-3 border-b">
                  <template v-slot:prepend>
                    <v-icon color="primary" class="mr-2" size="26">mdi-calendar-check</v-icon>
                  </template>
                  <v-card-title class="font-orbitron text-subtitle-1 font-weight-bold text-primary">
                    REGISTRO DE LA JORNADA
                  </v-card-title>
                  <v-card-subtitle class="font-rajdhani text-caption text-grey-lighten-1">
                    Anota tus ejercicios de hoy y recibe la evaluación de tus Coaches
                  </v-card-subtitle>
                  <template v-slot:append>
                    <v-btn
                      v-if="wakeLockSupported"
                      size="x-small"
                      :color="wakeLockActive ? 'accent' : 'grey-lighten-1'"
                      :variant="wakeLockActive ? 'flat' : 'tonal'"
                      :prepend-icon="wakeLockActive ? 'mdi-cellphone-check' : 'mdi-cellphone-lock'"
                      class="font-orbitron font-weight-bold wake-lock-btn"
                      :title="wakeLockActive ? 'Pantalla activa (toca para desactivar)' : 'Mantener pantalla encendida al entrenar'"
                      @click="toggleWakeLock"
                    >
                      <span class="d-none d-sm-inline">{{ wakeLockActive ? 'Pantalla Activa' : 'Mantener Pantalla' }}</span>
                      <span class="d-inline d-sm-none">{{ wakeLockActive ? 'Activa' : 'Pantalla' }}</span>
                    </v-btn>
                  </template>
                </v-card-item>

                <v-card-text class="pa-4 pa-sm-5">
                  <v-form @submit.prevent="submitDailyCheckin" ref="checkinForm">
                    <!-- Fecha de la Sesión -->
                    <v-text-field
                      v-model="sessionDate"
                      label="Fecha del Entrenamiento"
                      type="date"
                      variant="outlined"
                      density="comfortable"
                      color="primary"
                      prepend-inner-icon="mdi-calendar"
                      class="mb-4"
                      hide-details
                    ></v-text-field>

                    <!-- Lista Dinámica de Ejercicios del Día -->
                    <div class="mb-4">
                      <div class="d-flex align-center justify-space-between mb-2">
                        <span class="font-orbitron text-caption font-weight-bold text-white">
                          EJERCICIOS REALIZADOS:
                        </span>
                        <v-chip size="x-small" color="primary" variant="tonal" class="font-orbitron font-weight-bold">
                          {{ exerciseRows.length }} Ejercicio{{ exerciseRows.length > 1 ? 's' : '' }}
                        </v-chip>
                      </div>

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
                            title="Quitar ejercicio"
                          ></v-btn>
                        </div>

                        <v-row dense>
                          <!-- Selector con "Otro" seguido de "Insertar" -->
                          <v-col cols="12" sm="6">
                            <div class="d-flex align-center justify-space-between mb-1">
                              <span class="text-caption font-rajdhani text-grey-lighten-2">Ejercicio</span>
                              <v-btn
                                size="x-small"
                                variant="text"
                                color="accent"
                                class="font-orbitron font-weight-bold px-1"
                                @click="toggleCustomExercise(index)"
                              >
                                <v-icon size="14" class="mr-1">{{ row.showCustom ? 'mdi-chevron-up' : 'mdi-plus' }}</v-icon>
                                Otro
                              </v-btn>
                            </div>

                            <v-select
                              v-if="!row.showCustom"
                              v-model="row.exercise_id"
                              :items="exercises"
                              item-title="name"
                              item-value="id"
                              label="Selecciona ejercicio"
                              variant="outlined"
                              density="compact"
                              color="primary"
                              hide-details
                            >
                              <template v-slot:item="{ props, item }">
                                <v-list-item v-bind="props" :subtitle="item.raw.muscle_group"></v-list-item>
                              </template>
                              <template v-slot:append-item>
                                <v-divider class="my-1"></v-divider>
                                <v-list-item
                                  class="cursor-pointer text-accent font-orbitron text-caption font-weight-bold"
                                  prepend-icon="mdi-magnify-plus"
                                  @click="toggleCustomExercise(index)"
                                >
                                  Otro (Investigar e insertar...)
                                </v-list-item>
                              </template>
                            </v-select>

                            <div v-else class="custom-exercise-panel pa-2 rounded border bg-surface">
                              <div class="text-caption font-rajdhani text-grey-lighten-1 mb-1 d-flex align-center">
                                <v-icon size="14" color="accent" class="mr-1">mdi-earth</v-icon>
                                Escribe el ejercicio para investigarlo:
                              </div>
                              <div class="d-flex align-center gap-1">
                                <v-text-field
                                  v-model="row.customName"
                                  placeholder="Ej: Pike Push Ups..."
                                  variant="outlined"
                                  density="compact"
                                  color="accent"
                                  hide-details
                                  autofocus
                                  :disabled="row.researching"
                                  @keyup.enter="researchAndInsertExercise(index)"
                                  @keyup.esc="toggleCustomExercise(index)"
                                ></v-text-field>
                                <v-btn
                                  color="accent"
                                  variant="flat"
                                  height="40"
                                  class="font-orbitron font-weight-bold text-caption ml-1"
                                  :loading="row.researching"
                                  :disabled="!row.customName || !row.customName.trim() || row.researching"
                                  @click="researchAndInsertExercise(index)"
                                >
                                  <v-icon start size="16">mdi-plus</v-icon>
                                  Insertar
                                </v-btn>
                                <v-btn
                                  icon="mdi-close"
                                  size="x-small"
                                  variant="text"
                                  color="grey-lighten-1"
                                  :disabled="row.researching"
                                  @click="toggleCustomExercise(index)"
                                  title="Cancelar"
                                ></v-btn>
                              </div>
                              <div v-if="row.researching" class="text-caption font-rajdhani text-accent mt-1 d-flex align-center">
                                <v-progress-circular indeterminate size="12" width="2" color="accent" class="mr-1"></v-progress-circular>
                                Investigando en la web y clasificando grupo muscular...
                              </div>
                            </div>
                          </v-col>

                          <!-- Series -->
                          <v-col cols="6" sm="3" class="d-flex align-end">
                            <div class="metric-stepper w-100">
                              <span class="text-caption font-rajdhani text-grey-lighten-2 d-block mb-1">Series</span>
                              <div class="d-flex align-center metric-stepper-group">
                                <v-btn
                                  icon="mdi-minus"
                                  size="x-small"
                                  variant="tonal"
                                  color="primary"
                                  class="metric-step-btn"
                                  aria-label="Restar serie"
                                  @click="adjustRowMetric(index, 'sets', -1)"
                                ></v-btn>
                                <v-text-field
                                  v-model.number="row.sets"
                                  type="number"
                                  inputmode="numeric"
                                  pattern="[0-9]*"
                                  min="1"
                                  placeholder="0"
                                  variant="outlined"
                                  density="compact"
                                  color="primary"
                                  class="metric-stepper-input"
                                  hide-details
                                ></v-text-field>
                                <v-btn
                                  icon="mdi-plus"
                                  size="x-small"
                                  variant="tonal"
                                  color="primary"
                                  class="metric-step-btn"
                                  aria-label="Sumar serie"
                                  @click="adjustRowMetric(index, 'sets', 1)"
                                ></v-btn>
                              </div>
                            </div>
                          </v-col>

                          <!-- Repeticiones -->
                          <v-col cols="6" sm="3" class="d-flex align-end">
                            <div class="metric-stepper w-100">
                              <span class="text-caption font-rajdhani text-grey-lighten-2 d-block mb-1">Reps</span>
                              <div class="d-flex align-center metric-stepper-group">
                                <v-btn
                                  icon="mdi-minus"
                                  size="x-small"
                                  variant="tonal"
                                  color="primary"
                                  class="metric-step-btn"
                                  aria-label="Restar repetición"
                                  @click="adjustRowMetric(index, 'reps', -1)"
                                ></v-btn>
                                <v-text-field
                                  v-model.number="row.reps"
                                  type="number"
                                  inputmode="numeric"
                                  pattern="[0-9]*"
                                  min="1"
                                  placeholder="0"
                                  variant="outlined"
                                  density="compact"
                                  color="primary"
                                  class="metric-stepper-input"
                                  hide-details
                                ></v-text-field>
                                <v-btn
                                  icon="mdi-plus"
                                  size="x-small"
                                  variant="tonal"
                                  color="primary"
                                  class="metric-step-btn"
                                  aria-label="Sumar repetición"
                                  @click="adjustRowMetric(index, 'reps', 1)"
                                ></v-btn>
                              </div>
                            </div>
                          </v-col>
                        </v-row>
                      </div>

                      <v-btn
                        variant="tonal"
                        color="primary"
                        size="small"
                        block
                        prepend-icon="mdi-plus"
                        class="font-orbitron font-weight-bold mt-2"
                        @click="addExerciseRow"
                        :disabled="exerciseRows.length >= 10"
                      >
                        Agregar Otro Ejercicio
                      </v-btn>
                    </div>

                    <!-- Notas de la Jornada -->
                    <v-text-field
                      v-model="sessionNotes"
                      label="¿Cómo te sentiste hoy? (Opcional)"
                      placeholder="Ej: Sentí dolor en las piernas / Muy buena energía..."
                      variant="outlined"
                      density="compact"
                      color="primary"
                      prepend-inner-icon="mdi-notebook-outline"
                      class="mb-4"
                      hint="Si reportas dolor o molestia, Vegeta ajustará inmediatamente tus cuidados"
                      persistent-hint
                    ></v-text-field>

                    <!-- Telemetría Ki Diario + Esfera 4 Estrellas Shen-long -->
                    <div class="pa-3 rounded mb-4 bg-surface-variant border d-flex align-center justify-space-between dragon-ball-telemetry-box">
                      <div>
                        <div class="text-caption text-grey font-rajdhani">KI TOTAL ACUMULADO DEL DÍA</div>
                        <div class="text-h6 font-orbitron font-weight-black text-warning">
                          {{ computedDailyVolume }} <span class="text-caption font-rajdhani text-grey-lighten-1">reps en total</span>
                        </div>
                      </div>
                      <div class="dragon-ball-aura-wrapper">
                        <img
                          src="/assets/dragon_ball_4_stars.png"
                          alt="Esfera de 4 Estrellas de Shen-long"
                          class="dragon-ball-icon animate-pulse"
                          title="Esfera de 4 Estrellas de Shen-long"
                        />
                      </div>
                    </div>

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
            </v-col>

            <!-- Dictamen Inmediato del Coach para la Jornada -->
            <v-col cols="12" lg="6" class="pl-lg-3">
              <CoachVerdictCard
                v-if="activeSession"
                :session="activeSession"
                :inspector-loading="sourceInspector.loading"
                :format-date="formatSessionDate"
                @inspect-source="inspectRagSource"
              />

              <v-card v-else class="elevation-8 rounded-lg card-terminal border-goku" color="surface">
                <div class="pa-4 d-flex align-center justify-space-between border-b bg-goku-header">
                  <div class="d-flex align-center">
                    <v-avatar size="50" class="mr-3 elevation-4 border coach-avatar-frame" color="#FF6F00">
                      <img src="/assets/Goku-Manga-PNG-Images-HD.png" alt="Coach Goku" class="coach-avatar-thumb" />
                    </v-avatar>
                    <div>
                      <div class="text-caption text-grey-lighten-2 font-rajdhani">SALA DE GRAVEDAD 100G</div>
                      <div class="font-orbitron font-weight-black text-subtitle-1 text-white">GOKU Y VEGETA LISTOS</div>
                    </div>
                  </div>
                  <v-chip color="accent" variant="flat" size="small" class="font-weight-black font-orbitron">
                    ESPERANDO SESIÓN
                  </v-chip>
                </div>
                <v-card-text class="pa-5">
                  <div class="quote-container pa-3 rounded mb-3">
                    <v-icon size="20" color="primary" class="mr-1">mdi-format-quote-open</v-icon>
                    <p class="text-body-2 font-italic text-white d-inline">
                      ¡Hola, {{ currentUser.display_name || currentUser.username }}! Completa tu entrenamiento en el formulario de la izquierda. En cuanto lo guardes, Vegeta revisará tus articulaciones y yo te propondré la próxima rutina.
                    </p>
                  </div>
                  <div class="text-caption font-rajdhani text-grey-lighten-2">
                    Tip: Usa el menú <strong class="text-info">☰</strong> arriba a la izquierda para navegar entre tu Historial, Progreso y Chat con los Coaches.
                  </div>
                </v-card-text>
              </v-card>
            </v-col>
          </v-row>

          <!-- ===============================================================
               SECCIÓN 2: HISTORIAL DE JORNADAS + SHOWCASE GOKU Y VEGETA
               =============================================================== -->
          <div v-else-if="activeSection === 'history'" class="mx-auto history-section-container">
            <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-4">
              <div class="text-body-2 font-rajdhani text-grey-lighten-1">
                Mostrando <strong class="text-white">{{ sessions.length }}</strong> jornada{{ sessions.length === 1 ? '' : 's' }} registrada{{ sessions.length === 1 ? '' : 's' }}
              </div>
              <div class="d-flex align-center gap-2">
                <v-btn
                  variant="outlined"
                  color="primary"
                  size="small"
                  prepend-icon="mdi-plus"
                  class="font-orbitron text-caption font-weight-bold mr-2"
                  @click="selectSection('checkin')"
                >
                  Nuevo Check-in
                </v-btn>
                <v-btn
                  icon="mdi-refresh"
                  variant="tonal"
                  size="small"
                  color="primary"
                  :loading="loadingSessions"
                  title="Actualizar Historial"
                  @click="fetchSessionsHistory"
                ></v-btn>
              </div>
            </div>

            <!-- Estado Vacío / Cargando -->
            <v-card v-if="loadingSessions" class="pa-8 text-center card-terminal rounded-lg" color="surface">
              <v-progress-circular indeterminate color="primary" size="48"></v-progress-circular>
              <div class="mt-3 text-caption font-orbitron text-grey-lighten-2">Cargando jornadas diarias...</div>
            </v-card>

            <v-card v-else-if="(sessions || []).length === 0" class="pa-8 text-center card-terminal rounded-lg" color="surface">
              <v-icon size="52" class="mb-2 text-grey-lighten-1">mdi-calendar-blank-outline</v-icon>
              <div class="font-orbitron text-subtitle-1 text-white mb-1">Aún no tienes entrenamientos registrados</div>
              <div class="text-body-2 font-rajdhani text-grey-lighten-2 mb-4">
                Registra tu primera jornada para empezar a construir tu historial y detectar tu ritmo ideal.
              </div>
              <v-btn color="primary" class="font-orbitron font-weight-bold" @click="selectSection('checkin')">
                Registrar Primer Entrenamiento
              </v-btn>
            </v-card>

            <!-- Tarjetas de Registros por Fecha -->
            <v-row v-else dense class="daily-sessions-list">
              <v-col v-for="s in sessions" :key="s.id" cols="12" md="6" class="mb-2">
                <v-card
                  class="rounded-lg daily-session-card border h-100 d-flex flex-column"
                  :class="s.id === activeSession?.id ? 'active-history-card' : ''"
                  color="#182032"
                  variant="flat"
                  @click="openSessionDetail(s)"
                >
                  <div class="pa-4 flex-grow-1 d-flex flex-column">
                    <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-2">
                      <div class="d-flex align-center">
                        <v-avatar size="36" class="mr-2 coach-avatar-frame border" :color="s.coach_name === 'Goku' ? 'primary' : 'secondary'">
                          <img
                            :src="s.coach_name === 'Goku' ? '/assets/Goku-Manga-PNG-Images-HD.png' : '/assets/kindpng_1098041.png'"
                            :alt="s.coach_name || 'Goku'"
                            class="coach-avatar-thumb"
                          />
                        </v-avatar>
                        <div>
                          <div class="font-orbitron font-weight-bold text-white text-subtitle-2">
                            📅 {{ formatSessionDate(s.session_date) }}
                          </div>
                          <div class="text-caption font-rajdhani text-grey-lighten-1">
                            {{ s.balance_status }}
                          </div>
                        </div>
                      </div>

                      <v-chip
                        :color="(s.coach_name || 'Goku') === 'Goku' ? 'primary' : 'secondary'"
                        size="x-small"
                        variant="flat"
                        class="font-orbitron font-weight-bold"
                      >
                        Coach {{ s.coach_name || 'Goku' }}
                      </v-chip>
                    </div>

                    <div class="d-flex align-center justify-space-between pa-2 rounded bg-surface-variant mb-2">
                      <span class="font-orbitron text-caption text-grey-lighten-1">
                        Ki Total: <strong class="text-warning">{{ s.total_volume }} reps</strong>
                      </span>
                      <v-chip
                        :color="s.volume_diff > 0 ? 'accent' : (s.volume_diff < 0 ? 'error' : 'secondary')"
                        size="x-small"
                        :variant="s.volume_diff === 0 ? 'outlined' : 'flat'"
                        class="font-weight-black font-orbitron"
                      >
                        {{ s.volume_diff > 0 ? `+${s.volume_diff} reps` : (s.volume_diff < 0 ? `${s.volume_diff} reps` : 'Base') }}
                      </v-chip>
                    </div>

                    <div class="d-flex align-center flex-wrap gap-1 mb-2">
                      <v-chip
                        v-for="(ex, exIdx) in (s.exercises || [])"
                        :key="ex.exercise_id || exIdx"
                        size="x-small"
                        variant="tonal"
                        color="grey-lighten-2"
                        class="font-rajdhani mr-1 mb-1"
                      >
                        <strong>{{ ex.exercise_name }}</strong>: {{ ex.sets }}x{{ ex.reps }}
                      </v-chip>
                    </div>

                    <div class="text-caption font-rajdhani text-grey-lighten-2 pl-2 border-left-accent mt-auto pt-1">
                      <span class="font-weight-bold" :class="(s.coach_name || 'Goku') === 'Goku' ? 'text-primary' : 'text-info'">
                        {{ s.coach_name || 'Goku' }}:
                      </span>
                      {{ s.coach_feedback }}
                    </div>
                  </div>

                  <div class="px-4 pb-3 pt-1 d-flex justify-end border-t border-opacity-25">
                    <span class="text-caption font-orbitron text-info d-flex align-center">
                      Ver dictamen completo <v-icon size="14" class="ml-1">mdi-chevron-right</v-icon>
                    </span>
                  </div>
                </v-card>
              </v-col>
            </v-row>

            <!-- PNGs Medianos de Goku y Vegeta situados justo debajo de los registros de fechas -->
            <div class="coaches-presence-section mt-5 pa-4 rounded-lg border bg-surface-variant">
              <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-3 border-b pb-2">
                <div class="d-flex align-center">
                  <v-icon color="primary" size="22" class="mr-2">mdi-account-group</v-icon>
                  <span class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                    COACHES DE LA CÁMARA DE GRAVEDAD
                  </span>
                </div>
                <v-btn
                  size="x-small"
                  color="primary"
                  variant="tonal"
                  prepend-icon="mdi-chat-processing-outline"
                  class="font-orbitron font-weight-bold"
                  @click="selectSection('chat')"
                >
                  Consultar en Chat
                </v-btn>
              </div>

              <v-row dense class="align-center justify-space-around">
                <v-col cols="12" sm="6" class="text-center pa-2">
                  <div class="coach-preview-card pa-3 rounded-lg border border-goku">
                    <img
                      src="/assets/Goku-Manga-PNG-Images-HD.png"
                      alt="Coach Goku"
                      class="coach-medium-png"
                    />
                    <div class="font-orbitron font-weight-bold text-subtitle-2 text-primary mt-2">
                      COACH GOKU
                    </div>
                    <div class="font-rajdhani text-caption text-grey-lighten-2">
                      Entusiasta &bull; Próxima Rutina &bull; Motivación Saiyajin
                    </div>
                  </div>
                </v-col>

                <v-col cols="12" sm="6" class="text-center pa-2">
                  <div class="coach-preview-card pa-3 rounded-lg border border-vegeta">
                    <img
                      src="/assets/kindpng_1098041.png"
                      alt="Coach Vegeta"
                      class="coach-medium-png"
                    />
                    <div class="font-orbitron font-weight-bold text-subtitle-2 text-info mt-2">
                      COACH VEGETA
                    </div>
                    <div class="font-rajdhani text-caption text-grey-lighten-2">
                      Disciplina &bull; Precauciones &bull; Biomecánica &amp; Cuidados
                    </div>
                  </div>
                </v-col>
              </v-row>
            </div>
          </div>

          <!-- ===============================================================
               SECCIÓN 3: RADAR DE TENDENCIAS (PROGRESO POR EJERCICIO)
               =============================================================== -->
          <div v-else-if="activeSection === 'insights'" class="mx-auto insights-section-container">
            <div class="d-flex justify-end mb-4">
              <v-btn
                variant="tonal"
                color="primary"
                size="small"
                prepend-icon="mdi-refresh"
                class="font-orbitron text-caption font-weight-bold"
                :loading="loadingInsights"
                @click="fetchInsights"
              >
                Actualizar Análisis
              </v-btn>
            </div>

            <v-card v-if="loadingInsights" class="pa-8 text-center card-terminal rounded-lg" color="surface">
              <v-progress-circular indeterminate color="primary" size="48"></v-progress-circular>
              <div class="mt-3 text-caption font-orbitron text-grey-lighten-2">Analizando patrones y progreso...</div>
            </v-card>

            <v-card v-else-if="visibleInsights.length === 0" class="pa-8 text-center card-terminal rounded-lg" color="surface">
              <v-icon size="48" class="mb-2 text-grey-lighten-1">mdi-radar</v-icon>
              <div class="font-orbitron text-subtitle-1 text-white">No hay datos de análisis todavía</div>
              <div class="text-body-2 font-rajdhani text-grey-lighten-2 mt-1 mb-4">
                Registra al menos una jornada para ver tus proyecciones de crecimiento.
              </div>
              <v-btn color="primary" class="font-orbitron font-weight-bold" @click="selectSection('checkin')">
                Registrar Primer Entrenamiento
              </v-btn>
            </v-card>

            <v-row v-else dense>
              <v-col v-for="item in visibleInsights" :key="item.exercise_id" cols="12" md="6" class="mb-3">
                <v-card
                  class="insight-card rounded-lg border elevation-4 h-100"
                  :style="{ borderLeft: `5px solid ${getStatusColor(item.status)} !important` }"
                  color="#161E2E"
                >
                  <div class="pa-4">
                    <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-3">
                      <div class="d-flex align-center">
                        <v-icon :color="getStatusColor(item.status)" class="mr-2" size="26">
                          {{ getStatusIcon(item.status) }}
                        </v-icon>
                        <div>
                          <div class="font-orbitron font-weight-bold text-subtitle-1 text-white">
                            {{ item.exercise_name }}
                          </div>
                          <div class="text-caption text-grey-lighten-2 font-rajdhani">
                            {{ item.total_sessions }} sesiones &bull; Tendencia: {{ item.volume_trend }}
                          </div>
                        </div>
                      </div>

                      <v-chip :color="getStatusColor(item.status)" variant="flat" size="small" class="font-orbitron font-weight-black">
                        {{ item.status }}
                      </v-chip>
                    </div>

                    <v-row dense class="text-center my-2">
                      <v-col cols="4">
                        <div class="stat-box pa-2 rounded">
                          <div class="text-caption text-grey-lighten-2 font-rajdhani">VOLUMEN MEDIO</div>
                          <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                            {{ item.average_volume }} reps
                          </div>
                        </div>
                      </v-col>
                      <v-col cols="4">
                        <div class="stat-box pa-2 rounded">
                          <div class="text-caption text-grey-lighten-2 font-rajdhani">CRECIMIENTO</div>
                          <div
                            class="font-orbitron font-weight-black text-subtitle-2"
                            :class="(Number(item.weekly_growth_rate) || 0) > 0 ? 'text-accent' : ((Number(item.weekly_growth_rate) || 0) < 0 ? 'text-error' : 'text-grey-lighten-2')"
                          >
                            {{ (Number(item.weekly_growth_rate) || 0) > 0 ? `+${Number(item.weekly_growth_rate) || 0}%` : `${Number(item.weekly_growth_rate) || 0}%` }}
                          </div>
                        </div>
                      </v-col>
                      <v-col cols="4">
                        <div class="stat-box pa-2 rounded highlight-gold">
                          <div class="text-caption text-warning font-rajdhani font-weight-bold">OBJETIVO</div>
                          <div class="font-orbitron font-weight-black text-subtitle-2 text-warning">
                            {{ item.total_sessions === 0 ? 'Pendiente' : `${item.predicted_next_volume} reps` }}
                          </div>
                        </div>
                      </v-col>
                    </v-row>

                    <div class="pa-3 rounded mt-3 coach-prediction-box">
                      <p class="text-body-2 font-rajdhani text-white mb-2 font-italic">
                        <strong :class="(item.coach_name || 'Goku') === 'Goku' ? 'text-primary' : 'text-info'">Coach {{ item.coach_name || 'Goku' }}:</strong>
                        "{{ item.coach_prediction }}"
                      </p>
                      <div v-if="hasText(item.recommended_action)" class="recommended-action-box pa-2 rounded text-caption font-rajdhani text-white">
                        <strong class="text-accent">Recomendación:</strong> {{ item.recommended_action }}
                      </div>
                      <div
                        v-if="hasSources(item.knowledge_sources)"
                        class="mt-2 pt-2 border-t border-opacity-25 d-flex align-center flex-wrap gap-1"
                      >
                        <span class="text-caption text-grey-lighten-2 font-rajdhani mr-1">Fuentes:</span>
                        <v-chip
                          v-for="src in item.knowledge_sources.filter(hasText)"
                          :key="src"
                          size="x-small"
                          color="accent"
                          variant="tonal"
                          link
                          :disabled="sourceInspector.loading"
                          class="font-rajdhani font-weight-bold text-white mr-1 mb-1 rag-source-chip"
                          prepend-icon="mdi-file-document-outline"
                          append-icon="mdi-open-in-new"
                          @click.stop="inspectRagSource(src, item.exercise_name)"
                        >
                          {{ src }}
                        </v-chip>
                      </div>
                    </div>
                  </div>
                </v-card>
              </v-col>
            </v-row>
          </div>

          <!-- ===============================================================
               SECCIÓN 4: COMUNICADOR CAPSULE CORP (CHAT DIRECTO CON COACHES)
               =============================================================== -->
          <div v-else-if="activeSection === 'chat'" class="mx-auto chat-section-container">
            <v-card class="elevation-8 rounded-lg card-terminal border-secondary" color="surface">
              <div class="pa-4 border-b d-flex align-center justify-space-between bg-surface-variant">
                <div class="d-flex align-center">
                  <v-icon color="info" class="mr-2" size="24">mdi-chat-processing-outline</v-icon>
                  <div>
                    <div class="font-orbitron font-weight-bold text-subtitle-2 text-white">
                      COMUNICADOR HOLOGRÁFICO
                    </div>
                    <div class="text-caption text-grey-lighten-2 font-rajdhani">
                      Pregunta sobre rutinas, técnica, descansos o molestias físicas
                    </div>
                  </div>
                </div>
                <v-btn
                  variant="text"
                  size="small"
                  color="grey-lighten-2"
                  prepend-icon="mdi-delete-sweep-outline"
                  @click="clearChat"
                >
                  Limpiar
                </v-btn>
              </div>

              <div class="pa-4 pa-sm-5">
                <!-- Preguntas Sugeridas -->
                <div class="mb-3">
                  <div class="text-caption text-grey-lighten-2 font-rajdhani mb-2 font-weight-bold">
                    PREGUNTAS RÁPIDAS:
                  </div>
                  <div class="d-flex flex-wrap gap-2">
                    <v-chip
                      v-for="(sug, index) in suggestedQuestions"
                      :key="index"
                      size="small"
                      color="primary"
                      variant="outlined"
                      class="cursor-pointer font-rajdhani mb-1 mr-1"
                      :disabled="chatLoading"
                      @click="selectSuggestedQuestion(sug)"
                    >
                      <v-icon start size="small">mdi-message-question-outline</v-icon>
                      {{ sug }}
                    </v-chip>
                  </div>
                </div>

                <!-- Historial de Mensajes -->
                <div class="chat-container pa-4 rounded-lg border mb-3" ref="chatScrollContainer">
                  <div v-for="(msg, idx) in chatMessages" :key="idx" class="mb-4">
                    <!-- Mensaje de Usuario -->
                    <div v-if="msg.sender === 'user'" class="d-flex justify-end">
                      <div class="user-bubble pa-3 rounded-lg elevation-2">
                        <div class="d-flex align-center justify-end mb-1">
                          <span class="text-caption font-rajdhani text-grey-lighten-2 mr-1">
                            {{ currentUser.display_name || currentUser.username }}
                          </span>
                          <v-icon size="small" color="primary">mdi-account</v-icon>
                        </div>
                        <div class="text-body-2 font-rajdhani text-white">
                          {{ msg.text }}
                        </div>
                      </div>
                    </div>

                    <!-- Mensaje del Coach -->
                    <div v-else class="d-flex justify-start">
                      <div
                        class="coach-bubble pa-3 rounded-lg elevation-2"
                        :class="msg.coachName === 'Vegeta' ? 'coach-vegeta-bubble' : 'coach-goku-bubble'"
                      >
                        <div class="d-flex align-center flex-wrap gap-2 mb-1">
                          <v-avatar size="30" class="mr-2 coach-avatar-frame border" :color="msg.coachName === 'Vegeta' ? 'secondary' : 'primary'">
                            <img
                              :src="msg.coachName === 'Vegeta' ? '/assets/kindpng_1098041.png' : '/assets/Goku-Manga-PNG-Images-HD.png'"
                              :alt="msg.coachName || 'Goku'"
                              class="coach-avatar-thumb"
                            />
                          </v-avatar>
                          <span class="font-orbitron font-weight-bold text-caption mr-2" :class="msg.coachName === 'Vegeta' ? 'text-info' : 'text-primary'">
                            Coach {{ msg.coachName || 'Goku' }}
                          </span>
                          <v-chip
                            v-if="hasText(msg.detectedPattern)"
                            size="x-small"
                            color="info"
                            variant="tonal"
                            prepend-icon="mdi-calendar-sync"
                            class="ml-auto font-orbitron text-white"
                          >
                            {{ msg.detectedPattern }}
                          </v-chip>
                        </div>

                        <div class="text-body-2 font-rajdhani text-white mt-1 chat-answer-text">
                          {{ msg.text }}
                        </div>

                        <div v-if="hasText(msg.recommendedAction)" class="chat-action-box pa-2 rounded mt-2 text-caption font-rajdhani text-white">
                          <strong class="text-accent">ACCIÓN RECOMENDADA:</strong> {{ msg.recommendedAction }}
                        </div>

                        <div v-if="hasText(msg.precautionNote)" class="chat-precaution-box pa-2 rounded mt-2 text-caption font-rajdhani text-white">
                          <strong class="text-warning">PRECAUCIÓN:</strong> {{ msg.precautionNote }}
                        </div>

                        <div v-if="hasSources(msg.sources)" class="mt-2 pt-2 border-t border-opacity-25 d-flex align-center flex-wrap gap-1">
                          <span class="text-caption text-grey-lighten-2 font-rajdhani mr-1">Fuentes:</span>
                          <v-chip
                            v-for="src in msg.sources.filter(hasText)"
                            :key="src"
                            size="x-small"
                            color="accent"
                            variant="tonal"
                            link
                            :disabled="sourceInspector.loading"
                            class="font-rajdhani font-weight-bold text-white mr-1 mb-1 rag-source-chip"
                            prepend-icon="mdi-file-document-outline"
                            append-icon="mdi-open-in-new"
                            @click="inspectRagSource(src)"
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
                      <span class="text-caption font-rajdhani text-grey-lighten-1">Consultando a Goku y Vegeta...</span>
                    </div>
                  </div>
                </div>

                <!-- Input del Chat -->
                <v-form @submit.prevent="sendChatMessage">
                  <v-row dense>
                    <v-col cols="10" sm="11">
                      <v-text-field
                        v-model="chatInput"
                        placeholder="Escribe tu duda sobre ejercicios, recuperación o técnica..."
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
            </v-card>
          </div>
        </v-container>
      </v-main>

      <!-- MODAL DE DETALLE COMPLETO DE SESIÓN HISTÓRICA -->
      <v-dialog v-model="sessionDetail.open" max-width="680" scrollable>
        <v-card v-if="sessionDetail.session" color="#1E1E2F" class="rounded-lg border">
          <v-card-text class="pa-3">
            <CoachVerdictCard
              :session="sessionDetail.session"
              :inspector-loading="sourceInspector.loading"
              :format-date="formatSessionDate"
              @inspect-source="inspectRagSource"
            />
          </v-card-text>
          <v-card-actions class="pa-3 pt-0 justify-end">
            <v-btn
              color="primary"
              variant="flat"
              size="small"
              class="font-orbitron font-weight-bold text-white"
              @click="sessionDetail.open = false"
            >
              Cerrar Detalle
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-dialog>

      <!-- MODAL DE BIENVENIDA DUAL DE GOKU Y VEGETA TRAS LOGIN O REGISTRO -->
      <CoachWelcomeDialog
        v-model="welcomeDialog.open"
        :user-name="currentUser.display_name || currentUser.username"
        :is-new="welcomeDialog.isNew"
        :goku-message="welcomeDialog.gokuMessage"
        :vegeta-message="welcomeDialog.vegetaMessage"
        @close="welcomeDialog.open = false"
      />

      <!-- INSPECTOR DE FUENTE RAG -->
      <v-dialog v-model="sourceInspector.open" max-width="680" scrollable>
        <v-card class="rag-inspector-dialog-card border" color="#1E1E2F">
          <v-card-item class="rag-inspector-header py-3 border-b">
            <template v-slot:prepend>
              <v-icon color="accent" size="24" class="mr-2">mdi-file-document-outline</v-icon>
            </template>
            <v-card-title class="font-orbitron text-subtitle-2 font-weight-bold text-white">
              INSPECTOR DE MANUAL TÉCNICO
            </v-card-title>
            <v-card-subtitle class="font-rajdhani text-caption text-grey-lighten-2">
              {{ sourceInspector.sourceName }}
              <span v-if="hasText(sourceInspector.contextHint)"> &bull; Contexto: {{ sourceInspector.contextHint }}</span>
            </v-card-subtitle>
            <template v-slot:append>
              <v-btn
                icon="mdi-close"
                variant="text"
                size="small"
                color="grey-lighten-2"
                aria-label="Cerrar inspector"
                @click="sourceInspector.open = false"
              ></v-btn>
            </template>
          </v-card-item>

          <v-card-text class="pa-4 rag-inspector-body">
            <div v-if="sourceInspector.loading" class="text-center py-8">
              <v-progress-circular indeterminate color="info" size="42"></v-progress-circular>
              <div class="mt-3 text-body-2 font-rajdhani text-white">
                Consultando síntesis técnica de <strong>{{ sourceInspector.sourceName }}</strong>...
              </div>
            </div>

            <div v-else-if="hasText(sourceInspector.error)" class="rag-error-box pa-3 rounded">
              <div class="d-flex align-center mb-1">
                <v-icon color="error" size="20" class="mr-2">mdi-alert-circle</v-icon>
                <span class="font-orbitron text-caption font-weight-bold text-white">ERROR AL CONSULTAR FUENTE</span>
              </div>
              <div class="text-body-2 font-rajdhani text-white">{{ sourceInspector.error }}</div>
            </div>

            <div v-else>
              <div class="d-flex align-center justify-space-between flex-wrap gap-2 mb-3">
                <div class="d-flex align-center">
                  <v-avatar size="30" class="mr-2 coach-avatar-frame border" :color="sourceInspector.coachName === 'Vegeta' ? 'secondary' : 'primary'">
                    <img
                      :src="sourceInspector.coachName === 'Vegeta' ? '/assets/kindpng_1098041.png' : '/assets/Goku-Manga-PNG-Images-HD.png'"
                      :alt="sourceInspector.coachName || 'Goku'"
                      class="coach-avatar-thumb"
                    />
                  </v-avatar>
                  <span class="font-orbitron font-weight-bold text-caption" :class="sourceInspector.coachName === 'Vegeta' ? 'text-info' : 'text-primary'">
                    Coach {{ sourceInspector.coachName || 'Goku' }}
                  </span>
                </div>

                <v-chip
                  v-if="hasText(sourceInspector.detectedPattern)"
                  size="x-small"
                  color="info"
                  variant="tonal"
                  prepend-icon="mdi-calendar-sync"
                  class="font-orbitron text-white"
                >
                  {{ sourceInspector.detectedPattern }}
                </v-chip>
              </div>

              <div class="rag-inspector-answer pa-3 rounded mb-3 text-body-2 font-rajdhani text-white">
                {{ sourceInspector.answer }}
              </div>

              <div v-if="hasText(sourceInspector.recommendedAction)" class="chat-action-box pa-3 rounded mb-2 text-body-2 font-rajdhani text-white">
                <strong class="text-accent d-block mb-1 font-orbitron text-caption">ACCIÓN RECOMENDADA:</strong>
                {{ sourceInspector.recommendedAction }}
              </div>

              <div v-if="hasText(sourceInspector.precautionNote)" class="chat-precaution-box pa-3 rounded mb-3 text-body-2 font-rajdhani text-white">
                <strong class="text-warning d-block mb-1 font-orbitron text-caption">PRECAUCIÓN BIOMECÁNICA:</strong>
                {{ sourceInspector.precautionNote }}
              </div>
            </div>
          </v-card-text>

          <v-card-actions class="pa-3 border-t rag-inspector-actions justify-end">
            <v-btn
              variant="tonal"
              color="primary"
              size="small"
              prepend-icon="mdi-chat-processing-outline"
              class="font-orbitron font-weight-bold text-white"
              @click="continueSourceInChat"
            >
              Preguntar en Comunicador
            </v-btn>
            <v-btn
              variant="outlined"
              color="grey-lighten-2"
              size="small"
              class="font-orbitron"
              @click="sourceInspector.open = false"
            >
              Cerrar
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-dialog>
    </template>

    <!-- NOTIFICACIONES SNACKBAR -->
    <v-snackbar
      v-model="snackbar.show"
      :color="snackbar.color === 'error' ? '#4A1212' : '#123524'"
      timeout="4500"
      location="bottom right"
      class="capsule-snackbar"
    >
      <div class="d-flex align-center font-rajdhani font-weight-bold text-white">
        <v-icon start color="white">{{ snackbar.color === 'error' ? 'mdi-alert-circle' : 'mdi-check-circle' }}</v-icon>
        {{ snackbar.text }}
      </div>
      <template v-slot:actions>
        <v-btn variant="text" color="white" class="font-orbitron text-caption" @click="snackbar.show = false">Cerrar</v-btn>
      </template>
    </v-snackbar>
  </v-app>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import axios from 'axios'
import AuthGate from './components/AuthGate.vue'
import CoachWelcomeDialog from './components/CoachWelcomeDialog.vue'
import CoachVerdictCard from './components/CoachVerdictCard.vue'

const API_BASE_URL =
  import.meta.env.VITE_API_URL ||
  (window.location.port && window.location.port !== '3000'
    ? `http://${window.location.hostname || '127.0.0.1'}:3000/api`
    : '/api')

const TOKEN_STORAGE_KEY = 'cc_auth_token'

// Estado de Autenticación y Bienvenida
const authReady = ref(false)
const currentUser = ref(null)
const welcomeDialog = ref({
  open: false,
  isNew: false,
  gokuMessage: '',
  vegetaMessage: ''
})

// Navegación por Menú Hamburguesa
const drawer = ref(false)
const activeSection = ref('checkin')

const navSections = [
  {
    value: 'checkin',
    title: 'Entrenar Hoy',
    subtitle: 'Registra tus ejercicios y ve el consejo',
    icon: 'mdi-calendar-check',
    description: 'Anota tu rutina del día. Goku sugerirá tu siguiente paso y Vegeta cuidará tus articulaciones.'
  },
  {
    value: 'history',
    title: 'Historial de Fechas',
    subtitle: 'Tus jornadas pasadas y Coaches',
    icon: 'mdi-calendar-clock',
    description: 'Consulta tus días entrenados, ejercicios completados y al equipo de Coaches Saiyajin.'
  },
  {
    value: 'insights',
    title: 'Mi Progreso',
    subtitle: 'Tendencias y objetivos por ejercicio',
    icon: 'mdi-trending-up',
    description: 'Visualiza tu evolución de volumen, crecimiento y metas sugeridas por ejercicio.'
  },
  {
    value: 'chat',
    title: 'Preguntar a Coaches',
    subtitle: 'Chat directo con Goku y Vegeta',
    icon: 'mdi-chat-processing-outline',
    description: 'Resuelve dudas sobre técnica, descansos, progresiones o molestias físicas al instante.'
  }
]

const currentSectionMeta = computed(() => {
  return navSections.find(s => s.value === activeSection.value) || navSections[0]
})

const warriorInitial = computed(() => {
  const name = currentUser.value?.display_name || currentUser.value?.username || 'Z'
  return name.trim().charAt(0).toUpperCase() || 'Z'
})

const selectSection = (sectionValue) => {
  activeSection.value = sectionValue
  drawer.value = false
}

// Estado reactivo de datos
const exercises = ref([])
const sessions = ref([])
const insights = ref([])
const activeSession = ref(null)
const sessionDetail = ref({ open: false, session: null })

const loadingExercises = ref(false)
const loadingSessions = ref(false)
const loadingInsights = ref(false)
const submitting = ref(false)
const reindexing = ref(false)

const hasText = (val) => typeof val === 'string' && val.trim().length > 0
const hasSources = (arr) => Array.isArray(arr) && arr.some(item => hasText(item))

const normalizeDuration = (data) => {
  if (!data || typeof data !== 'object') return ''
  const rawDuration = data.ingestion_duration ?? data.ingestionDuration
  if (hasText(rawDuration)) return rawDuration.trim()
  if (typeof rawDuration === 'number' && !Number.isNaN(rawDuration)) {
    return rawDuration >= 1000 ? `${(rawDuration / 1000).toFixed(2)}s` : `${Math.round(rawDuration)}ms`
  }
  const durationMs = Number(data.duration_ms ?? data.durationMs)
  if (!Number.isNaN(durationMs) && durationMs > 0) {
    return durationMs >= 1000 ? `${(durationMs / 1000).toFixed(2)}s` : `${Math.round(durationMs)}ms`
  }
  return ''
}

const normalizeAskResponse = (data) => {
  const payload = data && typeof data === 'object' ? data : {}
  const rawSources = Array.isArray(payload.sources) ? payload.sources : []
  return {
    coachName: payload.coach_name || payload.coachName || 'Goku',
    answer: payload.answer || '¡Sigue entrenando con todo tu ki!',
    sources: rawSources.filter(hasText),
    detectedPattern: payload.detected_pattern ?? payload.detectedPattern ?? '',
    recommendedAction: payload.recommended_action ?? payload.recommendedAction ?? '',
    precautionNote: payload.precaution_note ?? payload.precautionNote ?? ''
  }
}

const getLocalYYYYMMDD = () => {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

const createEmptyExerciseRows = () => ([
  { exercise_id: null, sets: null, reps: null, showCustom: false, customName: '', researching: false }
])

const createInitialChatMessages = () => ([
  {
    sender: 'coach',
    coachName: 'Goku',
    text: '¡Hola! Bienvenido al comunicador de Capsule Corp. Pregúntame a mí o a Vegeta sobre sobrecarga progresiva, división de rutinas o recuperación.',
    sources: ['06_doctrina_gravedad_capsule_corp.md', '03_fisiologia_recuperacion_y_nutricion.md'],
    detectedPattern: '',
    recommendedAction: '',
    precautionNote: ''
  }
])

// Estado del Check-in Diario
const sessionDate = ref(getLocalYYYYMMDD())
const sessionNotes = ref('')
const exerciseRows = ref(createEmptyExerciseRows())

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

const chatMessages = ref(createInitialChatMessages())

const visibleInsights = computed(() => {
  return (insights.value || []).filter(item => Number(item.total_sessions) > 0)
})

// Inspector dedicado de Fuentes RAG
const sourceInspector = ref({
  open: false,
  loading: false,
  sourceName: '',
  contextHint: '',
  coachName: 'Goku',
  answer: '',
  detectedPattern: '',
  recommendedAction: '',
  precautionNote: '',
  sources: [],
  error: ''
})
let sourceRequestId = 0

const snackbar = ref({
  show: false,
  text: '',
  color: 'success'
})

// Cálculo reactivo del volumen total acumulado de la jornada en vivo
const computedDailyVolume = computed(() => {
  return exerciseRows.value.reduce((total, row) => {
    const s = Number(row.sets) || 0
    const r = Number(row.reps) || 0
    return total + (s * r)
  }, 0)
})

// Manejo de Autenticación y Bienvenida
const resetWorkspaceState = () => {
  sessions.value = []
  activeSession.value = null
  insights.value = []
  sessionDetail.value = { open: false, session: null }
  sessionDate.value = getLocalYYYYMMDD()
  sessionNotes.value = ''
  exerciseRows.value = createEmptyExerciseRows()
  chatInput.value = ''
  chatMessages.value = createInitialChatMessages()
  sourceRequestId++
  sourceInspector.value = {
    open: false,
    loading: false,
    sourceName: '',
    contextHint: '',
    coachName: 'Goku',
    answer: '',
    detectedPattern: '',
    recommendedAction: '',
    precautionNote: '',
    sources: [],
    error: ''
  }
}

const loadWorkspaceData = async () => {
  await Promise.all([fetchExercises(), fetchSessionsHistory(), fetchInsights()])
}

const handleAuthenticated = async (authPayload) => {
  resetWorkspaceState()
  if (authPayload?.token) {
    localStorage.setItem(TOKEN_STORAGE_KEY, authPayload.token)
    axios.defaults.headers.common['Authorization'] = `Bearer ${authPayload.token}`
  }
  currentUser.value = authPayload.user
  activeSection.value = 'checkin'

  welcomeDialog.value = {
    open: true,
    isNew: Boolean(authPayload.is_new),
    gokuMessage: authPayload.welcome?.goku_message || '¡Bienvenido a la cámara de gravedad!',
    vegetaMessage: authPayload.welcome?.vegeta_message || '¡Demuestra tu disciplina en el entrenamiento!'
  }

  await loadWorkspaceData()
}

const restoreSession = async () => {
  const token = localStorage.getItem(TOKEN_STORAGE_KEY)
  if (!token) {
    authReady.value = true
    return
  }

  axios.defaults.headers.common['Authorization'] = `Bearer ${token}`
  try {
    const res = await axios.get(`${API_BASE_URL}/auth/me`)
    if (res.data?.user) {
      currentUser.value = res.data.user
      await loadWorkspaceData()
    } else {
      localStorage.removeItem(TOKEN_STORAGE_KEY)
      delete axios.defaults.headers.common['Authorization']
      resetWorkspaceState()
    }
  } catch {
    localStorage.removeItem(TOKEN_STORAGE_KEY)
    delete axios.defaults.headers.common['Authorization']
    resetWorkspaceState()
  } finally {
    authReady.value = true
  }
}

const logout = async () => {
  try {
    if (localStorage.getItem(TOKEN_STORAGE_KEY)) {
      await axios.post(`${API_BASE_URL}/auth/logout`)
    }
  } catch {
    // Ignorar errores de red al cerrar sesión localmente
  } finally {
    localStorage.removeItem(TOKEN_STORAGE_KEY)
    delete axios.defaults.headers.common['Authorization']
    drawer.value = false
    currentUser.value = null
    welcomeDialog.value.open = false
    resetWorkspaceState()
    showSnackbar('Sesión cerrada. ¡Nos vemos en el próximo entrenamiento!', 'success')
  }
}

// Métodos para filas de ejercicios y opción "Otro" + "Insertar"
const addExerciseRow = () => {
  if (exerciseRows.value.length >= 10) return

  exerciseRows.value.push({
    exercise_id: null,
    sets: null,
    reps: null,
    showCustom: false,
    customName: '',
    researching: false
  })
}

const removeExerciseRow = (index) => {
  if (exerciseRows.value.length > 1) {
    exerciseRows.value.splice(index, 1)
  }
}

const adjustRowMetric = (index, field, delta) => {
  const row = exerciseRows.value[index]
  if (!row) return
  const current = Number(row[field])
  const base = Number.isFinite(current) && current > 0 ? Math.floor(current) : 0
  row[field] = Math.max(1, base + delta)
}

const toggleCustomExercise = (index) => {
  const row = exerciseRows.value[index]
  if (!row) return
  row.showCustom = !row.showCustom
  if (row.showCustom) {
    row.customName = ''
  }
}

const researchAndInsertExercise = async (index) => {
  const row = exerciseRows.value[index]
  if (!row || !row.customName || !row.customName.trim()) return

  row.researching = true
  const queryName = row.customName.trim()

  try {
    const res = await axios.post(`${API_BASE_URL}/exercises`, { name: queryName })
    const newEx = res.data
    if (newEx && newEx.id) {
      const exists = exercises.value.some(e => e.id === newEx.id)
      if (!exists) {
        exercises.value.push(newEx)
      }
      row.exercise_id = newEx.id
      row.showCustom = false
      row.customName = ''
      showSnackbar(`¡Ejercicio '${newEx.name}' investigado e insertado! Grupo: ${newEx.muscle_group}`, 'success')
    }
  } catch (err) {
    const errorMsg = err.response?.data?.error || err.message || 'Error al investigar ejercicio en la web'
    showSnackbar(errorMsg, 'error')
  } finally {
    row.researching = false
  }
}

// Carga de datos desde API
const fetchExercises = async () => {
  loadingExercises.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/exercises`)
    exercises.value = Array.isArray(res.data) ? res.data : []
  } catch {
    showSnackbar('Error al cargar catálogo de ejercicios', 'error')
  } finally {
    loadingExercises.value = false
  }
}

const fetchSessionsHistory = async () => {
  loadingSessions.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/sessions/history?limit=15`)
    sessions.value = Array.isArray(res.data) ? res.data : []
    if (sessions.value.length === 0) {
      activeSession.value = null
    } else if (!activeSession.value || !sessions.value.some(s => s.id === activeSession.value.id)) {
      activeSession.value = sessions.value[0]
    }
  } catch {
    showSnackbar('Error al cargar historial de jornadas', 'error')
  } finally {
    loadingSessions.value = false
  }
}

const fetchInsights = async () => {
  loadingInsights.value = true
  try {
    const res = await axios.get(`${API_BASE_URL}/analytics/insights`)
    insights.value = Array.isArray(res.data) ? res.data : []
  } catch {
    showSnackbar('Error al cargar análisis de progreso', 'error')
  } finally {
    loadingInsights.value = false
  }
}

const openSessionDetail = (sessionObj) => {
  activeSession.value = sessionObj
  sessionDetail.value = { open: true, session: sessionObj }
}

const submitDailyCheckin = async () => {
  if (!sessionDate.value) {
    showSnackbar('Selecciona una fecha para tu check-in', 'error')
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
      `¡Check-in registrado! Coach ${res.data.coach_name || 'Goku'} evaluó tu jornada.`,
      'success'
    )

    await Promise.allSettled([fetchSessionsHistory(), fetchInsights()])
  } catch (err) {
    const errorMsg = err.response?.data?.error || 'Error al guardar el check-in diario'
    showSnackbar(errorMsg, 'error')
  } finally {
    submitting.value = false
  }
}

const reindexKnowledgeBase = async () => {
  if (reindexing.value) return
  reindexing.value = true
  try {
    const res = await axios.post(`${API_BASE_URL}/rag/reindex`)
    const data = res.data && typeof res.data === 'object' ? res.data : {}
    const docs = data.documents_indexed ?? data.documentsIndexed ?? 0
    const chunks = data.chunks_indexed ?? data.chunksIndexed ?? 0
    const durationText = normalizeDuration(data)
    const durationSuffix = durationText ? ` en ${durationText}` : ''
    showSnackbar(`Manuales IA sincronizados: ${docs} docs, ${chunks} fragmentos${durationSuffix}`, 'success')
    await Promise.allSettled([fetchInsights(), fetchSessionsHistory()])
  } catch (err) {
    showSnackbar(err.response?.data?.error || 'Error al sincronizar los manuales IA', 'error')
  } finally {
    reindexing.value = false
  }
}

const sendChatMessage = async () => {
  const query = chatInput.value.trim()
  if (!query || chatLoading.value) return

  chatMessages.value.push({ sender: 'user', text: query })
  chatInput.value = ''
  chatLoading.value = true
  scrollToBottom()

  try {
    const res = await axios.post(`${API_BASE_URL}/rag/ask`, { question: query })
    const normalized = normalizeAskResponse(res.data)
    chatMessages.value.push({
      sender: 'coach',
      coachName: normalized.coachName,
      text: normalized.answer,
      sources: normalized.sources,
      detectedPattern: normalized.detectedPattern,
      recommendedAction: normalized.recommendedAction,
      precautionNote: normalized.precautionNote
    })
  } catch (err) {
    const errMsg = err.response?.data?.error || 'Error de comunicación con los coaches'
    chatMessages.value.push({
      sender: 'coach',
      coachName: 'Vegeta',
      text: `¡Maldición! Falló el comunicador: ${errMsg}`,
      sources: [],
      detectedPattern: '',
      recommendedAction: '',
      precautionNote: ''
    })
  } finally {
    chatLoading.value = false
    scrollToBottom()
  }
}

const inspectRagSource = async (sourceName, contextHint = '') => {
  if (!hasText(sourceName)) return
  const cleanSource = sourceName.trim()
  const cleanHint = hasText(contextHint) ? contextHint.trim() : ''
  const reqId = ++sourceRequestId

  sourceInspector.value = {
    open: true,
    loading: true,
    sourceName: cleanSource,
    contextHint: cleanHint,
    coachName: 'Goku',
    answer: '',
    detectedPattern: '',
    recommendedAction: '',
    precautionNote: '',
    sources: [],
    error: ''
  }

  const hintClause = cleanHint ? ` aplicado al contexto "${cleanHint}"` : ''
  const question = `Resume los principios técnicos clave y recomendaciones prácticas del documento ${cleanSource}${hintClause}.`

  try {
    const res = await axios.post(`${API_BASE_URL}/rag/ask`, { question })
    if (reqId !== sourceRequestId) return
    const normalized = normalizeAskResponse(res.data)
    sourceInspector.value = {
      ...sourceInspector.value,
      loading: false,
      coachName: normalized.coachName,
      answer: normalized.answer,
      detectedPattern: normalized.detectedPattern,
      recommendedAction: normalized.recommendedAction,
      precautionNote: normalized.precautionNote,
      sources: normalized.sources,
      error: ''
    }
  } catch (err) {
    if (reqId !== sourceRequestId) return
    sourceInspector.value = {
      ...sourceInspector.value,
      loading: false,
      error: err.response?.data?.error || 'No se pudo consultar la fuente en este momento.'
    }
  }
}

const continueSourceInChat = async () => {
  const src = sourceInspector.value.sourceName
  sourceInspector.value.open = false
  sessionDetail.value.open = false
  activeSection.value = 'chat'
  await nextTick()
  if (hasText(src)) {
    chatInput.value = `Explícame en detalle cómo aplicar ${src} en mi entrenamiento actual.`
  }
  scrollToBottom()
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
      text: '¡Canal reiniciado! Pregúntame lo que gustes sobre sobrecarga, técnicas o descansos.',
      sources: ['01_hipertrofia_y_sobrecarga_progresiva.md'],
      detectedPattern: '',
      recommendedAction: '',
      precautionNote: ''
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
  if (typeof dateStr !== 'string') return ''
  const clean = dateStr.trim().split('T')[0]
  if (!clean) return ''
  const parts = clean.split('-')
  if (parts.length === 3) {
    const year = Number(parts[0])
    const month = Number(parts[1])
    const day = Number(parts[2])
    if (!Number.isInteger(year) || !Number.isInteger(month) || !Number.isInteger(day)) {
      return clean
    }
    const date = new Date(year, month - 1, day)
    if (Number.isNaN(date.getTime())) return clean
    return date.toLocaleDateString('es-MX', {
      weekday: 'short',
      year: 'numeric',
      month: 'short',
      day: 'numeric'
    })
  }
  return clean
}

const showSnackbar = (text, color = 'success') => {
  snackbar.value.text = text
  snackbar.value.color = color
  snackbar.value.show = true
}

axios.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error?.response?.status
    const url = error?.config?.url || ''
    if (status === 401 && !url.includes('/auth/login') && !url.includes('/auth/register') && !url.includes('/auth/me')) {
      localStorage.removeItem(TOKEN_STORAGE_KEY)
      delete axios.defaults.headers.common['Authorization']
      drawer.value = false
      currentUser.value = null
      welcomeDialog.value.open = false
      resetWorkspaceState()
    }
    return Promise.reject(error)
  }
)

// Soporte PWA (instalación directa en Android) y Screen Wake Lock para entrenar en el patio
const deferredInstallPrompt = ref(null)
const canInstallPWA = computed(() => Boolean(deferredInstallPrompt.value))

const handleBeforeInstallPrompt = (event) => {
  event.preventDefault()
  deferredInstallPrompt.value = event
}

const handleAppInstalled = () => {
  deferredInstallPrompt.value = null
  showSnackbar('¡Capsule Corp instalada en tu dispositivo!', 'success')
}

const installPWA = async () => {
  if (!deferredInstallPrompt.value) return
  try {
    deferredInstallPrompt.value.prompt()
    await deferredInstallPrompt.value.userChoice
  } catch {
    // Ignorar cancelación del usuario
  } finally {
    deferredInstallPrompt.value = null
    drawer.value = false
  }
}

const wakeLockSupported = typeof navigator !== 'undefined' && 'wakeLock' in navigator
const wakeLockActive = ref(false)
const wakeLockDesired = ref(false)
let wakeLockSentinel = null

const acquireWakeLock = async () => {
  if (!wakeLockSupported) return false
  try {
    wakeLockSentinel = await navigator.wakeLock.request('screen')
    wakeLockActive.value = true
    wakeLockSentinel.addEventListener('release', () => {
      wakeLockActive.value = false
      wakeLockSentinel = null
    })
    return true
  } catch {
    wakeLockActive.value = false
    return false
  }
}

const releaseWakeLock = async () => {
  wakeLockDesired.value = false
  if (wakeLockSentinel) {
    try {
      await wakeLockSentinel.release()
    } catch {
      // Ignorar si ya fue liberado
    }
    wakeLockSentinel = null
  }
  wakeLockActive.value = false
}

const toggleWakeLock = async () => {
  if (wakeLockActive.value || wakeLockDesired.value) {
    await releaseWakeLock()
    showSnackbar('Bloqueo de pantalla restaurado', 'info')
    return
  }
  wakeLockDesired.value = true
  const acquired = await acquireWakeLock()
  if (acquired) {
    showSnackbar('Pantalla activa mientras entrenas', 'success')
  } else {
    wakeLockDesired.value = false
    showSnackbar('Tu navegador no permitió mantener la pantalla encendida', 'warning')
  }
}

const handleVisibilityChange = () => {
  if (document.visibilityState === 'visible' && wakeLockDesired.value && !wakeLockSentinel) {
    acquireWakeLock()
  }
}

onMounted(async () => {
  window.addEventListener('beforeinstallprompt', handleBeforeInstallPrompt)
  window.addEventListener('appinstalled', handleAppInstalled)
  document.addEventListener('visibilitychange', handleVisibilityChange)
  await restoreSession()
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeinstallprompt', handleBeforeInstallPrompt)
  window.removeEventListener('appinstalled', handleAppInstalled)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  releaseWakeLock()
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

.auth-loading-screen {
  min-height: 100vh;
  background-color: #121212;
}

.max-width-container {
  max-width: 1320px;
}

.history-section-container {
  max-width: 1120px;
}

.insights-section-container {
  max-width: 1160px;
}

.chat-section-container {
  max-width: 900px;
}

.drawer-profile-header {
  background: linear-gradient(180deg, #161d30 0%, #0f1422 100%);
}

.drawer-nav-item {
  border: 1px solid transparent;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.drawer-nav-item:hover {
  background-color: rgba(255, 255, 255, 0.04);
}

.hamburger-btn {
  border-radius: 10px;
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
  box-shadow: 0 0 15px rgba(255, 111, 0, 0.25) !important;
}

.border-vegeta {
  border: 2px solid #0d47a1 !important;
  box-shadow: 0 0 15px rgba(13, 71, 161, 0.3) !important;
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

.capsule-corp-logo {
  height: 44px;
  width: auto;
  max-width: 130px;
  object-fit: contain;
  filter: drop-shadow(0 2px 8px rgba(0, 168, 255, 0.45));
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

.coaches-presence-section {
  background-color: #151a2b !important;
  border: 1px solid rgba(255, 255, 255, 0.1) !important;
}

.coach-preview-card {
  background: rgba(11, 15, 25, 0.7);
  transition: transform 0.2s ease;
  min-height: 230px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.coach-preview-card:hover {
  transform: translateY(-4px);
}

.coach-medium-png {
  height: 155px;
  max-width: 100%;
  object-fit: contain;
  filter: drop-shadow(0 4px 12px rgba(0, 0, 0, 0.6));
}

.chat-container {
  height: 430px;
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

.dragon-ball-icon {
  width: 46px;
  height: 46px;
  object-fit: contain;
  display: block;
}

.dragon-ball-aura-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.custom-exercise-panel {
  background-color: #1a2236 !important;
  border: 1px solid #00e676 !important;
}

.animate-pulse {
  animation: pulse-shenlong 2s infinite ease-in-out;
}

@keyframes pulse-shenlong {
  0% {
    transform: scale(1);
    opacity: 0.95;
    filter: drop-shadow(0 0 6px rgba(255, 140, 0, 0.75));
  }
  50% {
    transform: scale(1.14);
    opacity: 1;
    filter: drop-shadow(0 0 16px rgba(255, 183, 3, 1)) drop-shadow(0 0 26px rgba(251, 133, 0, 0.85));
  }
  100% {
    transform: scale(1);
    opacity: 0.95;
    filter: drop-shadow(0 0 6px rgba(255, 140, 0, 0.75));
  }
}

.stat-box {
  background-color: #1C2438;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #FFFFFF;
}

.highlight-gold {
  background-color: rgba(255, 215, 0, 0.1) !important;
  border: 1px solid rgba(255, 215, 0, 0.45) !important;
}

.coach-prediction-box {
  background-color: #121826;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #FFFFFF;
}

.recommended-action-box {
  background-color: rgba(0, 230, 118, 0.1);
  border-left: 3px solid #00E676;
  color: #FFFFFF;
}

.chat-answer-text {
  white-space: pre-line;
  line-height: 1.45;
}

/* Alto Contraste para Inputs y Selects en Dark Theme */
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

:deep(.v-field__outline) {
  color: rgba(255, 255, 255, 0.28) !important;
}

:deep(.v-field--focused .v-field__outline) {
  color: #FF6F00 !important;
}

:deep(.v-field__append-inner .v-icon),
:deep(.v-field__prepend-inner .v-icon) {
  color: #FF6F00 !important;
  opacity: 1 !important;
}

:deep(input[type="date"]) {
  color: #FFFFFF !important;
  -webkit-text-fill-color: #FFFFFF !important;
  color-scheme: dark !important;
}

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

.rag-inspector-dialog-card {
  background-color: #1E1E2F !important;
  color: #FFFFFF !important;
  border: 1px solid rgba(0, 229, 255, 0.35) !important;
}

.rag-inspector-header {
  background-color: #141A2B !important;
  color: #FFFFFF !important;
}

.rag-inspector-body {
  background-color: #1E1E2F !important;
  color: #FFFFFF !important;
}

.rag-inspector-answer {
  background-color: #141A2B;
  border: 1px solid rgba(255, 255, 255, 0.12);
  color: #FFFFFF;
  white-space: pre-line;
  line-height: 1.5;
}

.rag-inspector-actions {
  background-color: #141A2B !important;
}

.rag-error-box {
  background-color: #2E1414;
  border: 1px solid rgba(255, 61, 0, 0.45);
  border-left: 4px solid #FF3D00;
  color: #FFFFFF;
}

.chat-action-box {
  background-color: #142822;
  border: 1px solid rgba(0, 230, 118, 0.32);
  border-left: 3px solid #00E676;
  color: #FFFFFF;
}

.chat-precaution-box {
  background-color: #231F14;
  border: 1px solid rgba(255, 215, 0, 0.35);
  border-left: 3px solid #FFD700;
  color: #FFFFFF;
}

.rag-source-chip {
  cursor: pointer !important;
  border: 1px solid rgba(0, 230, 118, 0.4) !important;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}

.rag-source-chip:hover {
  transform: translateY(-1px);
  box-shadow: 0 0 8px rgba(0, 230, 118, 0.35);
}

.capsule-snackbar .v-snackbar__wrapper {
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.capsule-app {
  padding-bottom: env(safe-area-inset-bottom, 0px);
}

.metric-stepper-group {
  gap: 4px;
}

.metric-step-btn {
  width: 34px !important;
  min-width: 34px !important;
  height: 40px !important;
  border-radius: 6px !important;
  touch-action: manipulation;
}

.metric-stepper-input :deep(input) {
  text-align: center;
  font-size: 16px !important;
  font-weight: 700;
  padding-left: 4px !important;
  padding-right: 4px !important;
  -moz-appearance: textfield;
}

.metric-stepper-input :deep(input::-webkit-outer-spin-button),
.metric-stepper-input :deep(input::-webkit-inner-spin-button) {
  -webkit-appearance: none;
  margin: 0;
}

.wake-lock-btn {
  touch-action: manipulation;
}

.pwa-install-item {
  border: 1px dashed rgba(0, 230, 118, 0.45);
  background: rgba(0, 230, 118, 0.08);
}
</style>
