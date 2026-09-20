# Verificación: catálogo TV, Top 10 y perfiles

Esta guía valida el flujo completo en una instalación con API, PostgreSQL, Redis y un Android TV conectado. No usar PIN reales ni grants en capturas, logs o tickets.

## Preparación

- Iniciar API con la migración `000021_profile_maturity_parental_and_movie_views` aplicada.
- Usar una cuenta activa con dos perfiles, uno Adulto y otro Kids.
- Tener al menos una película publicada para cada clasificación de edad que se vaya a comprobar.
- Para las comprobaciones de foco, repetir con la escala de animación del sistema en `0x` y en su valor normal.

## Checklist manual

1. En 720p, 1080p y 4K, enfocar cinco tarjetas seguidas en un rail de películas y series. Al ampliar una tarjeta, su vecina derecha debe desplazarse, quedar íntegra y poder recibir foco; al salir, vuelve a su posición sin previews residuales.
2. Abrir Inicio, Películas y Series desde la barra. Cada sección debe volver al inicio de su lista y mostrar backdrop, título, clasificación, Reproducir y Más información para su candidato hero.
3. Reproducir una película durante el umbral `min(120 s, 10 % de duración)` como Perfil A. Salir, volver a verla y confirmar que el contador agregado no aumenta por segunda vez. Reproducirla como Perfil B y confirmar que aumenta una sola vez más:

   ```sql
   SELECT profile_id, movie_id, qualified_at
   FROM movie_profile_views
   WHERE movie_id = '<movie-id>'
   ORDER BY qualified_at;

   SELECT movie_id, qualified_view_count
   FROM movie_view_stats
   WHERE movie_id = '<movie-id>';
   ```

4. En Inicio, comprobar que Top 10 aparece debajo del hero solo cuando tiene resultados. Cada card anuncia puesto y título, nunca el contador; OK abre el detalle correcto.
5. Desde el selector y desde Cuenta, abrir **Administrar perfiles**. Crear un perfil Kids, confirmar el valor inicial `7+`, guardar y comprobar que el foco vuelve al nuevo perfil. Cambiar a Adulto debe proponer `18+`; Kids nunca ofrece `18+`.
6. Configurar PIN desde el mando, confirmarlo y crear o editar un perfil. Repetir con PIN incorrecto: no debe ejecutarse la mutación. Cambiar el PIN debe revocar el grant anterior.
7. Como Kids con límite `7+`, comprobar que una película `13+` no aparece en catálogo y que una solicitud directa de reproducción por UUID tampoco se autoriza. Como Adulto, el contenido `18+` debe pedir PIN si no hay grant y permitir reproducción solo después de autorizarlo.
8. En un entorno de prueba, esperar la caducidad del grant (15 minutos) y confirmar que se vuelve a pedir PIN. Cerrar sesión y verificar que tampoco queda autorización temporal.
9. Con TalkBack, recorrer hero, Top 10, perfiles y keypad. Debe anunciar nombre/tipo/límite y puesto/título; el PIN no se muestra ni se verbaliza. Con escala `0x`, no debe duplicarse ningún overlay ni perderse el foco.

## Automatización ejecutada en este worktree

Ejecutado con éxito el 2026-09-17:

```text
cd backend && go test ./...
./gradlew :app:testLanDebugUnitTest \
  --tests com.tecnocable.go.presentation.screens.home.HomeViewModelTest \
  --tests com.tecnocable.go.presentation.screens.profiles.ProfileManagementViewModelTest \
  --tests com.tecnocable.go.presentation.screens.player.PlayerViewModelTest \
  --tests com.tecnocable.go.presentation.screens.account.AccountViewModelTest \
  :app:compileLanDebugAndroidTestKotlin :app:assembleLanDebug
```

Las pruebas instrumentadas compilan, pero requieren un Android TV/emulador conectado para ejecutarse. En esta sesión `adb devices` no reportó dispositivos; antes de liberar, ejecutar `connectedLanDebugAndroidTest` con `HomeScreenTest`, `ProfilesAccountScreenTest`, `ProfileManagementScreenTest` y `PlayerScreenTest`.

## Contratos operativos

- Top 10 solo incluye películas publicadas y permitidas para el perfil solicitado. El servidor decide el umbral y deduplica por `(perfil, película)`.
- Las mutaciones de perfil requieren `X-Parental-Grant`; el PIN se envía solo a las rutas parentales y nunca se guarda en Android.
- `parental_grant` se envía únicamente en la creación de playback y permanece en memoria hasta su caducidad.
