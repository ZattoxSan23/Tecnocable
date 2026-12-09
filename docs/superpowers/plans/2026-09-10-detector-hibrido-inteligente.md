# Detector híbrido inteligente de intros y créditos Implementation Plan

> Para trabajadores agenticos: ejecutar tarea por tarea con subagentes o en línea. Cada tarea usa pruebas antes de producción.

**Goal:** Detectar sugerencias individuales explicables, aprender de marcadores confirmados y aplicar al reproductor solo resultados seguros.

**Architecture:** media-analyzer extrae artefactos reutilizables de audio, escena, imagen y OCR fuera del API. Un detector individual propone rangos; patrones ya confirmados y consenso por pares elevan confianza. Admin revisa y confirma en tiempo real. Android TV consume únicamente marcadores detectados o manuales confirmados.

**Tech Stack:** Go, PostgreSQL, MinIO, FFmpeg, Chromaprint, Tesseract, SSE, React/Vite y Kotlin/Media3.

## Reglas globales

- [ ] No cambiar el diseño visual aprobado del reproductor.
- [ ] Individual genérico siempre queda REVIEW; nunca salta automáticamente.
- [ ] AUTO_APPLY requiere 3 episodios compatibles de 3 válidos, cobertura total, audio >= 0.80, posición válida y ninguna contradicción visual.
- [ ] SignalUnavailable y SignalContradicts son distintos. Cero no es automáticamente contradicción.
- [ ] Nunca escribir sobre MANUAL/CONFIRMED.
- [ ] FFmpeg, OCR, descargas y IA nunca corren en API ni en TV.
- [ ] Reintentos reutilizan el artefacto si fingerprint y versión del analizador son iguales.
- [ ] SSE entrega etapa, episodio, muestra y porcentaje; polling cada 2 segundos es fallback.

## Archivos principales

| Archivo | Responsabilidad |
| --- | --- |
| backend/internal/admin/domain/detection_signals.go | Señales, disponibilidad y decisión. |
| backend/internal/admin/application/media_feature_extractor.go | Puerto de extracción de características. |
| backend/internal/admin/application/individual_detector.go | Sugerencias por episodio. |
| backend/internal/admin/application/season_consensus.go | Consenso sin episodio base. |
| backend/internal/admin/adapters/intro/features.go | FFmpeg, Chromaprint y OCR. |
| backend/migrations/000019_hybrid_detection_artifacts.sql | Artefactos y patrones confirmados. |
| backend/internal/admin/adapters/postgres/repository.go | Caché y persistencia transaccional. |
| backend/internal/admin/adapters/http/handler.go | SSE, confirmar, descartar, reanalizar. |
| admin/src/main.tsx | Panel en tiempo real y acciones de revisión. |
| app/src/main/java/com/tecnocable/go/presentation/screens/player/PlaybackMarkerPolicy.kt | Gate seguro del reproductor. |

---

### Task 1: Modelar ausencia y contradicción de señales

**Files:**
- Create: backend/internal/admin/domain/detection_signals.go
- Modify: backend/internal/admin/domain/detection_v4.go
- Test: backend/internal/admin/domain/detection_signals_test.go

- [ ] Escribir prueba roja.

~~~go
func TestFullAudioConsensusAllowsUnavailableVisual(t *testing.T) {
    c := DetectionCandidate{
        EpisodeID: "e1", Kind: DetectionIntro, Scope: DetectionScopeSeasonConsensus,
        StartSeconds: 183, EndSeconds: 194, AudioScore: .808,
        CoverageScore: 1, PositionScore: 1, SupportCount: 3, ComparedCount: 3,
        Signals: DetectionSignals{Visual: SignalScore{Status: SignalUnavailable}},
    }
    if DecisionForCandidate(c, CandidateDecisionPolicy{AutoApplyEnabled:true}) != DecisionAutoApply {
        t.Fatal("full consensus must apply")
    }
}
func TestContradictoryVisualStaysReview(t *testing.T) {
    c := DetectionCandidate{
        EpisodeID: "e1", Kind: DetectionIntro, Scope: DetectionScopeSeasonConsensus,
        StartSeconds: 183, EndSeconds: 194, AudioScore: .91,
        CoverageScore: 1, PositionScore: 1, SupportCount: 3, ComparedCount: 3,
        Signals: DetectionSignals{Visual: SignalScore{Status: SignalContradicts, Score:.18}},
    }
    if DecisionForCandidate(c, CandidateDecisionPolicy{AutoApplyEnabled:true}) != DecisionReview {
        t.Fatal("contradiction must not apply")
    }
}
~~~

- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/domain -run 'TestFullAudio|TestContradictory' -count=1. Debe fallar porque faltan tipos.
- [ ] Implementar:

~~~go
type SignalStatus string
const (
    SignalUnavailable SignalStatus = "UNAVAILABLE"
    SignalAvailable SignalStatus = "AVAILABLE"
    SignalContradicts SignalStatus = "CONTRADICTS"
)
type SignalScore struct { Status SignalStatus; Score float64; Reason string }
type DetectionSignals struct { Audio, Visual, Scene, Text SignalScore }
~~~

Agregar Signals a DetectionCandidate. DecisionForCandidate devuelve AUTO_APPLY solo con 3/3, cobertura 1, audio >= .80, posición >= .70 y Visual distinto de SignalContradicts; individual devuelve REVIEW.
- [ ] Ejecutar: go test ./internal/admin/domain -count=1. Debe pasar.
- [ ] Confirmar: git add backend/internal/admin/domain && git commit -m "feat: model hybrid detection signals".

### Task 2: Guardar artefactos y patrones reutilizables

**Files:**
- Create: backend/migrations/000019_hybrid_detection_artifacts.sql
- Modify: backend/internal/admin/application/service.go
- Modify: backend/internal/admin/adapters/postgres/repository.go
- Test: backend/internal/admin/adapters/postgres/repository_hybrid_detection_test.go

- [ ] Escribir prueba roja.

~~~go
func TestArtifactReuseNeedsExactFingerprintAndVersion(t *testing.T) {
    a := application.EpisodeMediaArtifact{EpisodeID:"e1", SourceFingerprint:"sha256:a", AnalyzerVersion:"hybrid-v1", Status:"COMPLETED"}
    if !a.ReusableFor("sha256:a","hybrid-v1") || a.ReusableFor("sha256:b","hybrid-v1") {
        t.Fatal("artifact reuse is unsafe")
    }
}
~~~

- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/application -run TestArtifactReuse -count=1. Debe fallar.
- [ ] Crear las tablas:

~~~sql
CREATE TABLE episode_media_artifacts (
  episode_id UUID NOT NULL REFERENCES episodes(id) ON DELETE CASCADE,
  source_fingerprint TEXT NOT NULL, analyzer_version TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('PENDING','RUNNING','COMPLETED','FAILED')),
  duration_seconds BIGINT NOT NULL CHECK (duration_seconds > 0),
  audio_features JSONB NOT NULL DEFAULT '{}'::jsonb,
  visual_features JSONB NOT NULL DEFAULT '{}'::jsonb,
  scene_features JSONB NOT NULL DEFAULT '{}'::jsonb,
  text_features JSONB NOT NULL DEFAULT '{}'::jsonb,
  artifact_prefix TEXT NOT NULL DEFAULT '', error_message TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (episode_id,source_fingerprint,analyzer_version)
);
CREATE TABLE confirmed_marker_patterns (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  series_id UUID NOT NULL REFERENCES series(id) ON DELETE CASCADE,
  season_id UUID REFERENCES seasons(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK (kind IN ('INTRO','CREDITS','POST_CREDITS')),
  source_fingerprint TEXT NOT NULL, audio_signature JSONB NOT NULL,
  visual_signature JSONB NOT NULL DEFAULT '{}'::jsonb,
  median_duration_seconds BIGINT NOT NULL CHECK (median_duration_seconds > 0),
  confirmation_count INTEGER NOT NULL CHECK (confirmation_count > 0),
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX episode_media_artifacts_reuse_idx ON episode_media_artifacts(source_fingerprint,analyzer_version,status);
CREATE INDEX confirmed_marker_patterns_lookup_idx ON confirmed_marker_patterns(series_id,kind) WHERE active;
~~~

Implementar ReusableFor, GetReusableEpisodeArtifact, SaveEpisodeArtifact, FindConfirmedPatterns y SaveConfirmedPattern mediante transacciones.
- [ ] Ejecutar: go test ./internal/admin/application ./internal/admin/adapters/postgres -count=1. Debe pasar.
- [ ] Confirmar: git add backend/migrations backend/internal/admin && git commit -m "feat: cache detector artifacts and confirmed patterns".

### Task 3: Extraer características una vez por episodio

**Files:**
- Create: backend/internal/admin/application/media_feature_extractor.go
- Create: backend/internal/admin/adapters/intro/features.go
- Modify: backend/Dockerfile
- Test: backend/internal/admin/adapters/intro/features_test.go

- [ ] Escribir prueba roja.

~~~go
func TestFeatureExtractorUsesReducedStreamingProfile(t *testing.T) {
    extractor := intro.NewFeatureExtractor(&fakeRunner{outputs: map[string][]byte{
        "ffprobe":[]byte("3600.0\n"), "ffmpeg-scene":[]byte("pts_time:183.0 lavfi.scd.score:12.1\n"), "tesseract":[]byte("WEDNESDAY\n"),
    }})
    got, err := extractor.Extract(context.Background(), application.FeatureExtractionRequest{
        EpisodeID:"e1", Source:application.PlaybackSource{URL:"http://media/e1.mp4"},
        Profile:application.FeatureProfile{FrameWidth:320,FrameRate:1,AudioRate:11025},
    }, func(application.FeatureProgress){})
    if err != nil || got.DurationSeconds != 3600 || got.FrameWidth != 320 { t.Fatalf("got=%+v err=%v",got,err) }
}
~~~

- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/adapters/intro -run TestFeatureExtractorUsesReducedStreamingProfile -count=1. Debe fallar.
- [ ] Implementar FeatureProfile, FeatureProgress, EpisodeFeatureSet y MediaFeatureExtractor. El adaptador hace ffprobe una vez, audio mono 11025 Hz, FFmpeg scdet a 320 px/1 fps, OCR solo en frames candidatos y sube JSON compacto a MinIO cada 120 segundos de video.
- [ ] Añadir tesseract-ocr y datos spa/eng al Dockerfile. Usar context con timeout de 2 h, borrar temporales y nunca almacenar WAV/JPEG completos en RAM.
- [ ] Ejecutar: go test ./internal/admin/adapters/intro ./internal/admin/application -count=1. Debe pasar, incluyendo una fuente de 7200 segundos que reporta lotes.
- [ ] Confirmar: git add backend/Dockerfile backend/internal/admin && git commit -m "feat: extract bounded multimodal media features".

### Task 4: Proponer candidatos individuales honestos

**Files:**
- Create: backend/internal/admin/application/individual_detector.go
- Test: backend/internal/admin/application/individual_detector_test.go

- [ ] Escribir pruebas rojas.

~~~go
func TestIndividualDetectorFindsLateIntroAfterRecap(t *testing.T) {
    features := testFeatures(3600, audio(300,330,.92,"music"), scene(300,330,.81), text(301,329,.88,"WEDNESDAY"))
    intro := firstKind(DetectIndividual(features),domain.DetectionIntro)
    if intro.StartSeconds != 300 || intro.EndSeconds != 330 || intro.Scope != domain.DetectionScopeIndividual {
        t.Fatalf("intro=%+v",intro)
    }
    if DecisionForCandidate(intro,domain.CandidateDecisionPolicy{AutoApplyEnabled:true}) != domain.DecisionReview {
        t.Fatal("one episode must remain review")
    }
}
func TestIndividualDetectorSeparatesPostCredits(t *testing.T) {
    features := testFeatures(3600,text(3300,3420,.91,"CAST"),scene(3421,3590,.85),audio(3470,3590,.87,"dialogue"))
    got := DetectIndividual(features)
    if firstKind(got,domain.DetectionCredits).EndSeconds >= firstKind(got,domain.DetectionPostCredits).StartSeconds {
        t.Fatalf("overlap=%+v",got)
    }
}
~~~

- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/application -run TestIndividualDetector -count=1. Debe fallar.
- [ ] Implementar puntajes: intro = .35 audio + .25 visual + .20 escena + .10 OCR + .10 posición; créditos = .20 audio + .25 visual + .15 escena + .30 OCR + .10 posición. Exigir dos señales disponibles. Sin dos señales devolver NOT_FOUND, nunca 0-0.
- [ ] Buscar intro en toda la línea temporal; créditos en último 35%; post-créditos al volver diálogo/escena normal después de créditos.
- [ ] Ejecutar: go test ./internal/admin/application -run TestIndividualDetector -count=1. Debe pasar.
- [ ] Confirmar: git add backend/internal/admin/application && git commit -m "feat: detect explainable individual markers".

### Task 5: Aprender y consensuar sin usar E1 como base

**Files:**
- Create: backend/internal/admin/application/season_consensus.go
- Test: backend/internal/admin/application/season_consensus_test.go
- Modify: backend/internal/admin/application/intro_worker.go

- [ ] Escribir prueba roja.

~~~go
func TestConsensusUsesPairwiseMedian(t *testing.T) {
    got := BuildHybridConsensus([]domain.DetectionCandidate{
        audioCandidate("e1",183,194,.84), audioCandidate("e2",232,243,.85), audioCandidate("e3",151,162,.83),
    },nil,3)
    if len(got) != 3 || got[0].SupportCount != 3 || got[0].Scope != domain.DetectionScopeSeasonConsensus {
        t.Fatalf("consensus=%+v",got)
    }
}
func TestPatternRequiresExactFingerprint(t *testing.T) {
    p := application.ConfirmedMarkerPattern{SourceFingerprint:"sha256:a"}
    if !p.Matches("sha256:a") || p.Matches("sha256:b") { t.Fatal("unsafe pattern") }
}
~~~

- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/application -run 'TestConsensus|TestPattern' -count=1. Debe fallar.
- [ ] Crear aristas por similitud de audio o visual; calcular mediana de cada episodio contra todos los demás. Patrón confirmado aporta señal PATTERN solo si fingerprint o firma coinciden; nunca copiar timestamps sin verificación.
- [ ] Con 2 episodios crear REVIEW; con 2 de 3 conservar outlier individual; con 3 de 3 aplicar política del Task 1.
- [ ] Ejecutar: go test ./internal/admin/application ./internal/admin/domain -count=1. Debe pasar.
- [ ] Confirmar: git add backend/internal/admin/application && git commit -m "feat: learn pairwise marker consensus".

### Task 6: Pipeline incremental y progreso real

**Files:**
- Modify: backend/internal/admin/application/intro_worker.go
- Modify: backend/cmd/media-analyzer/main.go
- Modify: deploy/compose.yaml
- Test: backend/internal/admin/application/intro_worker_test.go

- [ ] Escribir pruebas rojas para reintento que no llama extractor si existe artefacto COMPLETED y para etapas PROBE, FEATURES, INDIVIDUAL_DECISION, GROUP_CONSENSUS, PERSISTENCE y COMPLETED.
- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/application -run 'TestWorkerReusesArtifact|TestWorkerReportsStages' -count=1. Debe fallar.
- [ ] Orquestar: fingerprint, carga/extracción, detección individual, patrones, consenso y persistencia transaccional. Mantener lock por season_id y reintentos de red 5 s, 15 s, 45 s; luego FAILED con causa.
- [ ] Mantener media-analyzer con 1 CPU, 1 GB, auto apply configurable y retención de artefactos de 30 días.
- [ ] Ejecutar: go test ./internal/admin/application ./cmd/media-analyzer -count=1 && docker compose -f deploy/compose.yaml config -q. Debe pasar.
- [ ] Confirmar: git add backend/cmd/media-analyzer backend/internal/admin/application/intro_worker.go deploy/compose.yaml && git commit -m "feat: run incremental hybrid analysis".

### Task 7: Admin de revisión y SSE

**Files:**
- Modify: backend/internal/admin/adapters/http/handler.go
- Modify: backend/cmd/api/main.go
- Modify: backend/internal/admin/adapters/postgres/repository.go
- Modify: admin/src/main.tsx
- Modify: admin/src/styles.css
- Test: backend/internal/admin/adapters/http/hybrid_detection_test.go

- [ ] Escribir prueba roja para POST /v1/admin/episodes/e1/detection-candidates/INTRO/confirm: debe actualizar automático, crear patrón y nunca modificar un episodio manual.
- [ ] Ejecutar: GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/adapters/http -run TestConfirmCandidate -count=1. Debe fallar.
- [ ] Registrar confirmar, descartar y reanalizar episodio. Confirmar selecciona candidato vigente, usa WHERE detection_method distinto de MANUAL y escribe audit log. Descartar conserva evidencia. Reanálisis invalida solo el artefacto afectado y consenso dependiente.
- [ ] Mostrar en Admin rango, Audio/Visual/Escena/OCR con Disponible, No disponible o Contradice; soporte, decisión y botones Aplicar intro, Aplicar créditos, Descartar y Reanalizar. Mantener diseño actual y SSE con fallback.
- [ ] Ejecutar: go test ./internal/admin/adapters/http -count=1 && npm run build. Debe pasar.
- [ ] Confirmar: git add backend/internal/admin/adapters/http backend/cmd/api/main.go backend/internal/admin/adapters/postgres admin/src && git commit -m "feat: review hybrid candidates live in admin".

### Task 8: Gate del reproductor y calibración

**Files:**
- Modify: backend/internal/catalog/adapters/http/series_handler.go
- Modify: backend/internal/catalog/adapters/postgres/series_repository.go
- Modify: app/src/main/java/com/tecnocable/go/presentation/screens/player/PlaybackMarkerPolicy.kt
- Test: app/src/test/java/com/tecnocable/go/presentation/screens/player/PlaybackMarkerPolicyTest.kt
- Create: backend/internal/admin/application/detection_metrics.go
- Create: docs/detection-hybrid-calibration.md

- [ ] Escribir pruebas rojas: REVIEW no muestra Saltar intro; DETECTED sí lo muestra dentro del rango; métrica acepta diferencia de 2 s al inicio y 3 s al final.
- [ ] Ejecutar: ./gradlew :app:testStagingDebugUnitTest --tests '*PlaybackMarkerPolicyTest*'. Debe fallar hasta filtrar API.
- [ ] API solo entrega MANUAL/CONFIRMED o AUTOMATIC/DETECTED con intervalo válido. REVIEW, FAILED, NOT_FOUND y 0-0 se vuelven null. Player conserva callbacks Media3 y ticker solo cerca de límite verificable.
- [ ] Crear dataset etiquetado de mínimo 100 episodios y 20 series. Medir precisión, recall, MAE de inicio/fin y falsos positivos por género. Elevar autoaplicación global solo con precisión >= .99 y cobertura >= .90 independientes.
- [ ] Ejecutar: ./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug && go test ./internal/admin/application -run TestMetrics -count=1. Debe pasar.
- [ ] Confirmar: git add backend/internal/catalog app/src backend/internal/admin/application/detection_metrics.go docs/detection-hybrid-calibration.md && git commit -m "feat: gate verified tv markers and calibrate detector".

## Verificación final

- [ ] Ejecutar go test ./... desde backend fuera del sandbox si los tests HTTP requieren listener local.
- [ ] Ejecutar npm run build desde admin.
- [ ] Ejecutar ./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug.
- [ ] Ejecutar docker compose -f deploy/compose.yaml config -q y git diff --check.
- [ ] Construir y desplegar api, media-analyzer y admin.
- [ ] Validar: 1 episodio queda REVIEW; 2 queda REVIEW; 3/3 se aplica; MANUAL no cambia; TV no muestra Saltar intro para REVIEW.
- [ ] Probar SSE con desconexión de 5 segundos y reconexión; la barra debe continuar desde el último estado.

## Self-review

- [x] Cubre individual, aprendizaje, consenso, créditos, post-créditos, Admin y TV.
- [x] Corrige el problema actual: ausencia visual no se interpreta como contradicción.
- [x] Cada tarea inicia con prueba, comando y resultado esperado.
- [x] Nunca deja al reproductor adivinar ni sobrescribir cambios manuales.

