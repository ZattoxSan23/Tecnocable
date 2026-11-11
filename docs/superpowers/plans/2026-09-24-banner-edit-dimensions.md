# Reencuadre y altura configurable de banners Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** editar el recorte de campañas existentes y permitir alturas como 1920×200, reflejadas en la web y la TV.

**Architecture:** reutilizar el editor Canvas y descargar el asset público actual como `File` local antes de recortar, sin dibujar URL remota directamente. Persistir una fracción de altura por campaña (predeterminada 0.125), propagarla por Go/PG/API/Android y exportar JPEG con dimensiones elegidas. Ningún endpoint nuevo ni cambio de reproducción.

**Tech Stack:** React/Vite/Canvas/Vitest, Go/PostgreSQL, Kotlin/Compose/Coil.

## Global Constraints

- Conservar campañas existentes con 12,5 % de altura, imagen y programación actuales.
- Ancho exportado 1280, 1920 o 3840 px; alto elegido implica entre 8 % y 25 % de pantalla 16:9. 1920×200 equivale a 18,5 % aprox.
- No estirar la imagen; usar `cover` y mostrar el recorte real. Máximo 5 MB en API.
- Una descarga, recorte o subida fallida no debe cambiar `asset_id` ni publicar nada.
- El panel debe distinguir dimensiones del archivo y altura en TV.

---

### Tarea 1: contrato de geometría y archivo editable

**Archivos:** `admin/src/bannerCrop.ts`, `admin/src/bannerCrop.test.ts`, `admin/src/components/AdBannerCropEditor.tsx`.

- [x] RED: probar `computeCrop(..., targetWidth, targetHeight)` para 1920×200 y `exportBanner(..., 1920, 200)`; probar descarga a `File` y fallo de red/MIME.
- [x] GREEN: aceptar ancho/alto elegidos en Canvas y editor; descargar asset actual con `fetch`, convertirlo a `File` local, y ofrecer reintento/cambio de archivo.
- [x] VERIFY: `cd admin && npm test -- src/bannerCrop.test.ts`.

### Tarea 2: persistencia y render consistente

**Archivos:** `backend/internal/advertising/domain/campaign.go`, `backend/internal/advertising/application/service.go`, `backend/internal/advertising/adapters/http/campaign_response.go`, `backend/internal/advertising/adapters/http/handler.go`, `backend/internal/advertising/adapters/postgres/repository.go`, `backend/migrations/000032_advertising_height_fraction.sql`, `app/src/main/java/com/tecnocable/go/domain/model/BannerAd.kt`, `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`, `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteAdvertisingRepository.kt`, `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt`.

- [x] RED: Go valida rango 0.08–0.25 y conserva 0.125 por defecto; Compose comprueba la altura de campaña a 800×450; API acepta 1920×200.
- [x] GREEN: migración con default 0.125/check, JSON `height_fraction`, repositorio, DTO y `fillMaxHeight` con límites seguros. Permitir proporción de archivo correspondiente en upload.
- [x] VERIFY: `cd backend && go test ./internal/advertising/...`; test instrumentado `BottomBannerAdTest`.

### Tarea 3: flujo de web y regresión

**Archivos:** `admin/src/main.tsx`, `admin/src/components/AdPlayerPreview.tsx`, `admin/src/styles.css`, pruebas específicas.

- [x] RED: edición antigua permite entrar al editor desde asset existente; 1920×200 cambia preview/metadata; cancelar/fallar conserva asset previo.
- [x] GREEN: control de tamaño legible con ancho y alto, preview proporcional, guardar `height_fraction` solo tras confirmar el recorte; al guardar campaña persiste junto al asset.
- [x] VERIFY: Vitest específicos, `npx tsc --noEmit`, Vite a `/tmp`, Go y Android; `git diff --check`. No publicar campaña real en pruebas.
