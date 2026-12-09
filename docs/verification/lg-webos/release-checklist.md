# Checklist de entrega LG webOS

- [ ] Modelo mínimo y modelo reciente: webOS, firmware y Developer Mode registrados.
- [ ] API alcanzable desde la TV; Origin real medido y CORS limitado; manifiestos y segmentos CDN probados.
- [ ] MP4, HLS VOD y live con imagen, audio, seek y pistas: [matriz de media](media-matrix.md).
- [ ] Login manual y QR, perfiles/PIN, catálogo, búsqueda, series, canales, Mi lista y Cuenta comparados con Android.
- [ ] Reanudación, lease/heartbeat/release, expiración URL, límite concurrente y cierre de sesión comprobados.
- [ ] Controles, tráilers, previews, anuncios/audiencia, mando, teclado, Magic Remote y suspensión comprobados.
- [ ] Capturas Android/LG con mismo fixture a 1080p revisadas; diferencias aceptadas explícitamente.
- [ ] 60 min VOD, 60 min live, 100 cambios de título, 50 entradas/salidas y 10 suspensiones sin fallos ni fuga sostenida.
- [ ] `.ipk` funcional construido con `VITE_API_BASE_URL` real, `ares-package --check dist`, instalación limpia/actualización y SHA-256 registrados.
- [ ] Pasos de instalación/rollback y datos de revisión LG definidos antes de distribución.

Estado al 2026-10-08: sin equipo LG ni URL del API real confirmados; este checklist no autoriza publicación.
