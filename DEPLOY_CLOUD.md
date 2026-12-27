# Despliegue en Railway (Plan Free) e Instalación en Android (PWA)

Esta guía te permite publicar **Capsule Corp Training Tracker** en **Railway** de forma gratuita y sin tarjeta, para usarlo desde tu teléfono Android (instalado como app en pantalla completa) sin dejar tu laptop encendida, sincronizando automáticamente tus entrenamientos entre el celular y la laptop.

> **Estado actual:** este proyecto ya está en el plan **Free** de Railway ($0/mes, sin tarjeta ni pago por uso). No hay que esperar al final del trial ni cambiar nada después: la app usa **App Sleeping** (duerme sin tráfico y despierta con la siguiente visita). Si el crédito mensual gratuito se agota, Railway pausa el servicio hasta el siguiente ciclo; sin método de pago registrado no puede cobrar nada.

**URL actual del despliegue:** `https://capsule-corp-training-production.up.railway.app`

---

## Qué incluye el Plan Free de Railway

- **$5 de uso al mes** sin tarjeta de crédito (se reinicia cada ciclo, no se acumula).
- **1 proyecto** con hasta **3 servicios**, cada uno de hasta **1 vCPU / 0.5 GB de RAM**.
- **1 volumen persistente de 0.5 GB** (suficiente: tu base SQLite ronda los 86 KB).
- Un subdominio público HTTPS `*.up.railway.app` por servicio.
- Los servicios **duermen tras 5–10 minutos sin tráfico saliente** y despiertan con la siguiente petición (cold start de unos segundos). Los datos del volumen se conservan.
- Si se agota el crédito mensual, el servicio se pausa hasta el siguiente ciclo; **no hay cobros porque no hay tarjeta registrada**.

---

## Variables de Entorno Clave

| Variable | Requerida | Valor de ejemplo | Descripción |
| :--- | :---: | :--- | :--- |
| `PORT` | No | *(inyectada por Railway)* | **No la configures manualmente**: Railway la inyecta y la app ya la lee. Localmente vale `3000`. |
| `DB_DRIVER` | Recomendada | `sqlite` | Evita la búsqueda de Firebird y arranca directo con SQLite. |
| `SQLITE_PATH` | Recomendada | `/data/capsule_tracker.db` | Ruta de la BD SQLite dentro del volumen persistente montado en `/data`. |
| `CAPSULE_AUTH_SECRET` | **Sí (producción)** | *(cadena aleatoria larga)* | Clave para firmar sesiones HMAC-SHA256. **No la cambies** tras desplegar para no cerrar sesión en tu celular. |
| `TZ` | Opcional | `America/Mexico_City` | Zona horaria para fechas de check-in. |
| `LLAMA_API_URL` | Opcional | Ver sección de IA abajo | Endpoint OpenAI-compatible para Coach IA externo. Si se omite, usa el Coach determinista integrado. |
| `LLAMA_MODEL_ALIAS` | Opcional | `llama-3.3-70b-versatile` | Modelo a solicitar en la API externa. |
| `LLAMA_API_KEY` | Opcional | `gsk_...` o clave Gemini | Token Bearer enviado en `Authorization` hacia `LLAMA_API_URL`. |

No necesitas Firebird, Redis, Qdrant ni el embedder en Railway: la app tiene *fallbacks* automáticos a SQLite, almacenamiento en memoria y Coach determinista. Las sesiones normales sobreviven a los reinicios porque el token HMAC es autocontenido y se valida contra SQLite.

---

## Despliegue paso a paso en Railway

Railway usa **Railpack** por defecto, así que configura explícitamente el builder **Dockerfile** para que compile el frontend Vue, compile el binario Go y sirva API + frontend en el mismo servicio.

1. Sube tus cambios a GitHub (rama `main`):
   ```powershell
   git push origin main
   ```
2. Entra a [railway.app](https://railway.app) con tu cuenta de GitHub y crea un proyecto:
   - **New Project** → **Deploy from GitHub repo** → selecciona `capsule-corp-training-tracker`.
   - Si el repo es privado, autoriza a Railway para acceder a él.
   - En **Settings → Build → Builder**, selecciona **Dockerfile** (`/Dockerfile`).
3. Crea el **volumen persistente**:
   - En el servicio, abre el menú contextual (o **Settings → Volumes**) → **Add Volume**.
   - Mount path: `/data`
   - Tamaño: `0.5 GB` (el incluido en Free).
4. Configura las **Variables** del servicio (pestaña **Variables**):
   ```text
   DB_DRIVER=sqlite
   SQLITE_PATH=/data/capsule_tracker.db
   CAPSULE_AUTH_SECRET=<genera-una-clave-larga-y-aleatoria>
   TZ=America/Mexico_City
   ```
   Para generar una clave aleatoria en PowerShell:
   ```powershell
   [Convert]::ToBase64String((1..48 | ForEach-Object { Get-Random -Max 256 }))
   ```
5. Configura el **Healthcheck** en **Settings → Deploy → Healthcheck Path**:
   ```text
   /health
   ```
6. Genera el dominio público en **Settings → Networking → Generate Domain**.
   - Copia la URL `https://<algo>.up.railway.app`.
7. Lanza/espera el deploy (Railway lo inicia al crear el servicio; si ya existía, haz **Deploy** o push a `main`).
8. Verifica la salud en `https://<tu-app>.up.railway.app/health` (debe responder `"status":"ok"`).

> **Nota:** el proyecto ya está en **Free**; no actives Hobby ni agregues tarjeta. La opción "Downgrade to Free" no aparece mientras el trial está activo.

### (Opcional) Subir tu `capsule_tracker.db` existente al volumen

Si ya tienes entrenamientos guardados localmente y quieres conservarlos, usa la CLI de Railway:

```powershell
npm install -g @railway/cli
railway login
railway link          # elige el proyecto y el servicio
railway volume files upload --overwrite ./capsule_tracker.db /capsule_tracker.db
railway volume files list /
```

La ruta `/capsule_tracker.db` es la raíz del volumen, que al estar montado en `/data` corresponde a `/data/capsule_tracker.db`. Hazlo justo después del primer deploy (sin haber usado la app) y luego reinicia el servicio desde el dashboard para que tome la base importada. Si prefieres empezar de cero, sáltate este paso: la app crea las tablas automáticamente al arrancar.

---

## Coach IA en la Nube (Opcional y Gratis)

Si no configuras nada, la app usa el **Coach determinista + RAG** integrado (rápido y sin costo). Si quieres que Goku y Vegeta respondan con un LLM real sin prender tu laptop, agrega estas variables en Railway:

### Con Groq (capa gratuita, muy rápido)
```text
LLAMA_API_URL=https://api.groq.com/openai/v1/chat/completions
LLAMA_MODEL_ALIAS=llama-3.3-70b-versatile
LLAMA_API_KEY=TU_API_KEY_DE_GROQ
```

### Con Google Gemini (endpoint compatible con OpenAI)
```text
LLAMA_API_URL=https://generativelanguage.googleapis.com/v1beta/openai/chat/completions
LLAMA_MODEL_ALIAS=gemini-2.5-flash
LLAMA_API_KEY=TU_API_KEY_DE_GEMINI
```

---

## Instalar en tu Android (PWA)

1. Abre tu URL HTTPS de Railway (ej. `https://<tu-app>.up.railway.app`) en **Google Chrome** en Android.
2. Inicia sesión en tu cuenta.
3. Abre el menú lateral (`☰`) y toca **"Instalar en Android"**, o bien toca el menú de Chrome (`⋮`) → **"Instalar aplicación"** (o *"Agregar a la pantalla principal"*).
4. La app aparecerá con el ícono de **Capsule Corp**, abrirá en **pantalla completa** sin barra del navegador, tendrá botones táctiles **`−` / `+`** para series y reps, y un botón **"Pantalla Activa"** en *Registro de la Jornada* para que el celular no se bloquee mientras entrenas en el patio.

---

## Notas y solución de problemas

- **El primer acceso tarda unos segundos:** es el *cold start* tras dormir el servicio. Las peticiones siguientes son rápidas.
- **Deploy falla por healthcheck:** revisa los logs del deploy y confirma que el volumen está montado en `/data` y que `SQLITE_PATH=/data/capsule_tracker.db`.
- **No hay cargos inesperados:** sin tarjeta en Railway, al agotar el crédito el servicio simplemente se pausa.
- **Dominio propio:** el plan Free de servicios contenedor incluye el subdominio `*.up.railway.app`; los dominios personalizados no están incluidos en Free.
- **El deploy sigue usando Railpack aunque ya elegiste Dockerfile:** `railway redeploy` puede reutilizar el build anterior. Ejecuta `railway up --detach -y` (o **Deploy** desde el dashboard) para forzar un build nuevo; verifica con `railway deployment list --json` que el deployment muestre `builder=DOCKERFILE`.
