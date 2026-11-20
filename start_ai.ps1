# Script para arrancar el servidor local de IA (llama.cpp)
Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "  Iniciando Motor IA de Capsule Corp (llama.cpp + Llama 1B)" -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "Servidor escuchando en: http://127.0.0.1:8080" -ForegroundColor Green
Write-Host "Presiona Ctrl+C en esta ventana para detener el modelo." -ForegroundColor Yellow

.\ai\llama-server.exe -m ai\model.gguf -c 2048 --port 8080 --host 127.0.0.1
