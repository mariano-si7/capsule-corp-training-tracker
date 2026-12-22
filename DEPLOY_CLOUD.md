# Despliegue 24/7 en la Nube e Instalación en Android (PWA)

Esta guía te permite usar **Capsule Corp Training Tracker** desde tu teléfono Android (instalado como app en pantalla completa) sin dejar tu laptop encendida, sincronizando automáticamente tus entrenamientos entre el celular y la laptop.

---

## Variables de Entorno Clave

| Variable | Requerida | Valor de ejemplo | Descripción |
| :--- | :---: | :--- | :--- |
| `PORT` | No | `3000` | Puerto HTTP (Fly.io, Railway y Render lo inyectan automáticamente). |
| `DB_DRIVER` | Recomendada | `sqlite` | Salta la búsqueda de Firebird y arranca directo con SQLite. |
| `SQLITE_PATH` | Recomendada | `/data/capsule_tracker.db` | Ruta de la BD SQLite en el volumen persistente. |
| `CAPSULE_AUTH_SECRET` | **Sí (producción)** | *(cadena aleatoria larga)* | Clave para firmar sesiones HMAC-SHA256. **No la cambies** tras desplegar para no cerrar sesión en tu celular. |
| `TZ` | Opcional | `America/Mexico_City` | Zona horaria para fechas de check-in. |
| `LLAMA_API_URL` | Opcional | Ver sección de IA abajo | Endpoint OpenAI-compatible para Coach IA externo. Si se omite, usa el Coach determinista integrado. |
| `LLAMA_MODEL_ALIAS` | Opcional | `llama-3.3-70b-versatile` | Modelo a solicitar en la API externa. |
| `LLAMA_API_KEY` | Opcional | `gsk_...` o clave Gemini | Token Bearer enviado en `Authorization` hacia `LLAMA_API_URL`. |

---

## Opción A: Despliegue Rápido en Fly.io (Recomendado)

El proyecto ya incluye `fly.toml` con HTTPS automático, volumen persistente `/data` y auto-encendido bajo demanda (la app se duerme cuando no entrenas y despierta en ~1 segundo sin cerrar tu sesión).

1. Instala `flyctl` e inicia sesión:
   ```powershell
   powershell -Command "iwr https://fly.io/install.ps1 -useb | iex"
   fly auth login
   ```
2. Crea la app usando la plantilla (elige un nombre único si `capsule-corp-training` está ocupado):
   ```powershell
   fly launch --copy-config --no-deploy
   ```
3. Crea el volumen persistente de 1 GB para SQLite (en la misma región que `primary_region`, por defecto `iad`):
   ```powershell
   fly volumes create capsule_data --region iad --size 1
   ```
4. Configura tu secreto de autenticación (genera uno largo y único):
   ```powershell
   fly secrets set CAPSULE_AUTH_SECRET="cambia-esto-por-una-clave-secreta-larga-y-unica"
   ```
5. Despliega:
   ```powershell
   fly deploy
   ```
6. Verifica salud en `https://<tu-app>.fly.dev/health`.

### (Opcional) Subir tu `capsule_tracker.db` existente a Fly.io
Si ya tienes entrenamientos guardados localmente en `capsule_tracker.db` y quieres conservarlos:
```powershell
fly ssh sftp shell
# Dentro del shell SFTP:
put capsule_tracker.db /data/capsule_tracker.db
exit
fly apps restart
```

---

## Opción B: Railway / Render / VPS con Docker

En cualquier proveedor que soporte `Dockerfile`:
1. Conecta este repositorio o sube la imagen construida desde el `Dockerfile`.
2. Monta un **volumen / disco persistente** en `/data`.
3. Configura estas variables de entorno:
   - `DB_DRIVER=sqlite`
   - `SQLITE_PATH=/data/capsule_tracker.db`
   - `CAPSULE_AUTH_SECRET=<tu-clave-secreta-larga>`
   - `TZ=America/Mexico_City`
4. Configura el Health Check en `/health`.
5. *(Solo si usas un VPS propio sin HTTPS automático)*: puedes acceder de forma privada instalando **Tailscale** en el VPS y ejecutando `tailscale serve --bg http://127.0.0.1:3000` para obtener HTTPS privado automático.

---

## Coach IA en la Nube (Opcional y Gratis)

Si no configuras nada, la app utiliza el **Coach determinista + RAG local** integrado (rápido y sin costo). Si quieres que Goku y Vegeta respondan con un LLM real sin prender tu laptop:

### Con Groq (capa gratuita, muy rápido)
```powershell
fly secrets set \
  LLAMA_API_URL="https://api.groq.com/openai/v1/chat/completions" \
  LLAMA_MODEL_ALIAS="llama-3.3-70b-versatile" \
  LLAMA_API_KEY="TU_API_KEY_DE_GROQ"
```

### Con Google Gemini (endpoint compatible con OpenAI)
```powershell
fly secrets set \
  LLAMA_API_URL="https://generativelanguage.googleapis.com/v1beta/openai/chat/completions" \
  LLAMA_MODEL_ALIAS="gemini-2.5-flash" \
  LLAMA_API_KEY="TU_API_KEY_DE_GEMINI"
```

---

## Instalar en tu Android (PWA)

1. Abre tu URL HTTPS (ej. `https://<tu-app>.fly.dev`) en **Google Chrome** en Android.
2. Inicia sesión en tu cuenta.
3. Abre el menú lateral (`☰`) y toca **"Instalar en Android"**, o bien toca el menú de Chrome (`⋮`) → **"Instalar aplicación"** (o *"Agregar a la pantalla principal"*).
4. La app aparecerá con el ícono de **Capsule Corp**, abrirá en **pantalla completa** sin barra del navegador, tendrá botones táctiles **`−` / `+`** para series y reps, y un botón **"Pantalla Activa"** en *Registro de la Jornada* para que el celular no se bloquee mientras entrenas en el patio.
