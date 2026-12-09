# Conversión automática de clasificaciones extranjeras

> **Para ejecutar:** aplicar las tareas en esta sesión con pruebas antes de cada cambio; no modificar títulos ya aprobados en bloque.

**Objetivo:** Si TMDB no informa una certificación peruana, asignar automáticamente una edad interna a partir de clasificaciones extranjeras reconocidas de películas y series.

**Arquitectura:** La política versionada mapea etiquetas por proveedor, país y tipo de obra. La resolución prefiere Perú; sin Perú toma el nivel más restrictivo entre países reconocidos y conserva la etiqueta y el país elegidos como evidencia. Etiquetas desconocidas o conflictos peruanos quedan `UNRATED`.

**Tecnología:** Go, PostgreSQL, React/TypeScript, Vitest y pruebas Go.

## Restricciones

- La conversión extranjera es una regla interna de Tecnocable, no una certificación peruana.
- `is_adult` permanece independiente de la edad `18+`.
- No alterar ni republicar clasificaciones de títulos existentes.
- El panel debe mostrar fuente y país; la decisión editorial manual sigue disponible.

## Tarea 1: Resolver y registrar la edad

Archivos: `backend/internal/admin/application/rating_resolution.go`, `service.go`, pruebas `rating_resolution_test.go` y `service_test.go`.

1. Agregar pruebas fallidas para TMDB US `PG`, MX `A`, AR `ATP`, prioridad PE, máximo nivel extranjero, etiqueta extranjera desconocida y procedencia `TMDB_FOREIGN`.
2. Ejecutar `go test ./internal/admin/application -run 'TestResolveRatingCandidates|TestForeignRating' -count=1` desde `backend`; comprobar la falla esperada.
3. Implementar selección determinista y guardar `rating_review` con país, etiqueta, referencia y versión de política.
4. Repetir las pruebas hasta verde.

## Tarea 2: Versionar equivalencias

Archivos: `backend/internal/admin/application/rating_policy.json`, migración `backend/migrations/000044_rating_foreign_fallback.sql`, pruebas de política.

1. Probar las equivalencias de letras y edades numéricas que se usarán en películas y series.
2. Aumentar versión del JSON y sembrar una versión SQL nueva solo si sigue activa la política inicial; conservar cualquier política personalizada.
3. Ejecutar pruebas Go y migración en la base local; consultar versión y reglas activas.

## Tarea 3: Explicar la conversión en el panel

Archivos: `admin/src/components/RatingReview.tsx`, su prueba, `backend/api/rating-review.md` y guía operativa.

1. Probar el mensaje cuando falta PE pero hay equivalencias extranjeras.
2. Mostrar que se aplicó una edad interna automática con país y etiqueta originales visibles.
3. Ejecutar `npm test -- --run` y `npm run build` en `admin`; desplegar API y panel locales y verificar una ficha real sin cambiar su publicación.
