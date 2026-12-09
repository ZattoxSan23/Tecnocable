import { useState } from 'react'
import { OfficeScene, type SceneAgent } from './scene/OfficeScene'
import {
  AGENTS,
  CHANNELS,
  CORE,
  NODES,
  PIPELINE,
  PROVIDERS,
  STATS,
  TOOLBOX,
  TOOLS,
} from './data/hermes'
import {
  clockOf,
  formatTokens,
  timeAgo,
  useHermesLive,
  useSessionDetail,
  type LiveEvent,
} from './lib/useHermesLive'

const EVENT_LABEL: Record<LiveEvent['kind'], string> = {
  prompt: 'entrada',
  reply: 'respuesta',
  thinking: 'razonando',
  tool: 'herramienta',
  system: 'sistema',
}

function nodeColor(id: string): string {
  return NODES.find((node) => node.id === id)?.color ?? '#22d3ee'
}

export default function App() {
  const [selectedAgent, setSelectedAgent] = useState<string | null>(null)
  const [showChat, setShowChat] = useState(false)
  const { snapshot, connected, error } = useHermesLive()
  const current = snapshot?.activeSessions[0] ?? snapshot?.sessions[0] ?? null
  const { detail, loading: detailLoading } = useSessionDetail(current?.id ?? null)
  const gatewayOnline = snapshot?.gateway.online ?? false
  const online = connected && gatewayOnline
  const liveTool = snapshot?.activity.toolbox?.lastTool
  const feed = snapshot?.events.slice(0, 12) ?? []
  const delegations = snapshot?.delegations.slice(0, 4) ?? []
  const usage = snapshot?.usage.slice(0, 5) ?? []
  const trackedNodes = NODES.filter((node) => node.id !== 'core')
  const currentTool =
    current?.activity?.match(/remaining: ([a-z_]+)/i)?.[1] ?? liveTool ?? null

  const crew: SceneAgent[] = [CORE, ...AGENTS].map((node) => ({
    id: node.id,
    label: node.label,
    role: node.role ?? '',
    model: node.model ?? '',
    color: node.color,
    active: Boolean(snapshot?.activity[node.id]?.active),
    tool: snapshot?.activity[node.id]?.lastTool ?? null,
  }))
  const activeCrew = crew.filter((agent) => agent.active)
  const selectedAgentNode = [CORE, ...AGENTS].find((node) => node.id === selectedAgent) ?? null
  const chatStatus =
    current?.activity || (current?.active ? 'procesando…' : 'sin actividad reciente')

  return (
    <div className="app">
      <div className="scanlines" aria-hidden="true" />
      <div className="aurora aurora-one" aria-hidden="true" />
      <div className="aurora aurora-two" aria-hidden="true" />

      <header className="nav">
        <a className="brand" href="#top">
          <span className="brand-mark">N</span>
          <span className="brand-text">
            NEXUS<span className="brand-thin">/agency</span>
          </span>
        </a>
        <nav className="nav-links" aria-label="Secciones">
          <a href="#vivo">En vivo</a>
          <a href="#red">Oficina</a>
          <a href="#proveedores">Proveedores</a>
          <a href="#agentes">Agentes</a>
          <a href="#flujo">Flujo</a>
          <a href="#canales">Canales</a>
        </nav>
        <span className={`nav-status${online ? '' : ' is-offline'}`} title={error ?? undefined}>
          <span className="pulse-dot" />
          {online ? 'Hermes online' : connected ? 'gateway frío' : 'Hermes local'}
        </span>
      </header>

      <main id="top">
        <section className="hero">
          <div className="hero-copy">
            <span className="eyebrow">Agencia de IA · una oficina viva por cada chat</span>
            <h1>
              Un chat, un equipo:{' '}
              <span className="grad">míralos caminar, sentarse y pasarse el trabajo.</span>
            </h1>
            <p className="hero-lead">
              Así se ve un único chat de Hermes por dentro. El núcleo coordina y
              los especialistas (architect, research, fast y reviewer) caminan a
              la mesa holográfica, se sientan en su escritorio y se pasan la
              información en tiempo real. Haz clic en un agente para ver qué está
              haciendo.
            </p>
            <div className="hero-actions">
              <a className="btn btn-primary" href="#agentes">
                Conocer los agentes
              </a>
              <a className="btn btn-ghost" href="#flujo">
                Ver cómo trabajan
              </a>
            </div>
            <dl className="hero-facts">
              <div>
                <dt>Núcleo</dt>
                <dd>gpt-6-sol</dd>
              </div>
              <div>
                <dt>Proveedores</dt>
                <dd>Nous + Codex</dd>
              </div>
              <div>
                <dt>Paralelismo</dt>
                <dd>hasta 3 agentes</dd>
              </div>
            </dl>
          </div>

          <div className="scene-wrap" id="red">
            <div className="scene-chrome">
              <span className="scene-tag">OFICINA NEXUS · 3D</span>
              <span className={`scene-live${online ? '' : ' is-offline'}`}>
                <span className="pulse-dot" />
                {online
                  ? `${currentTool ? `ejecutando ${currentTool}` : 'en vivo'} · ${
                      activeCrew.length
                    } activo${activeCrew.length === 1 ? '' : 's'}`
                  : 'sin telemetría'}
              </span>
            </div>

            <div className="scene-canvas">
              <OfficeScene
                title={current?.title ?? 'Sala de operaciones'}
                source={current?.source ?? 'hermes'}
                status={chatStatus}
                agents={crew}
                selectedAgentId={selectedAgent}
                onSelectAgent={setSelectedAgent}
              />
            </div>

            <div className="scene-hint">
              Arrastra para orbitar · clic en un agente para ver qué hace · la mesa central es el chat
            </div>

            {!selectedAgentNode && current && (
              <button
                type="button"
                className="scene-detail-btn"
                onClick={() => setShowChat((value) => !value)}
              >
                {showChat ? 'Ocultar detalle' : 'Ver detalle del chat'}
              </button>
            )}

            {selectedAgentNode ? (
              <aside
                className="node-panel agent-panel"
                style={{ ['--node-color' as string]: selectedAgentNode.color }}
              >
                <div className="node-panel-head">
                  <span className="node-kind">Agente · {selectedAgentNode.role}</span>
                  <button
                    type="button"
                    className="node-close"
                    onClick={() => setSelectedAgent(null)}
                    aria-label="Cerrar detalle"
                  >
                    ×
                  </button>
                </div>
                <h3>{selectedAgentNode.label}</h3>
                <div className="chat-status">
                  <span
                    className={`chat-state${
                      crew.find((agent) => agent.id === selectedAgentNode.id)?.active
                        ? ' is-active'
                        : ''
                    }`}
                  >
                    {crew.find((agent) => agent.id === selectedAgentNode.id)?.active
                      ? 'trabajando'
                      : 'en espera'}
                  </span>
                  <span>
                    {crew.find((agent) => agent.id === selectedAgentNode.id)?.tool
                      ? `tool · ${crew.find((agent) => agent.id === selectedAgentNode.id)?.tool}`
                      : selectedAgentNode.badge}
                  </span>
                </div>
                <div className="chat-tags">
                  <code>{selectedAgentNode.model}</code>
                  <span>{selectedAgentNode.role}</span>
                </div>
                <p className="node-detail">{selectedAgentNode.detail}</p>
                {current && (
                  <p className="chat-activity">
                    En el chat: {current.title}
                    <br />
                    {chatStatus}
                  </p>
                )}
              </aside>
            ) : (
              showChat &&
              current && (
                <aside
                  className="node-panel chat-panel"
                  style={{ ['--node-color' as string]: nodeColor(current.node) }}
                >
                  <div className="node-panel-head">
                    <span className="node-kind">
                      Chat · {current.source} {current.active ? '· en vivo' : ''}
                    </span>
                    <button
                      type="button"
                      className="node-close"
                      onClick={() => setShowChat(false)}
                      aria-label="Ocultar detalle"
                    >
                      ×
                    </button>
                  </div>
                  <h3>{current.title}</h3>
                  <div className="chat-status">
                    <span className={`chat-state${current.active ? ' is-active' : ''}`}>
                      {current.active ? 'trabajando' : 'en pausa'}
                    </span>
                    <span>última señal hace {timeAgo(current.lastAt)}</span>
                  </div>
                  <div className="chat-tags">
                    <code>{current.model}</code>
                    <span>{current.role}</span>
                    {current.parentId && <span>subagente</span>}
                  </div>
                  <p className="chat-activity">
                    {current.activity ||
                      (current.active ? 'procesando…' : 'sin actividad reciente')}
                  </p>
                  <dl className="chat-metrics">
                    <div>
                      <dt>Mensajes</dt>
                      <dd>{current.messages}</dd>
                    </div>
                    <div>
                      <dt>Tools</dt>
                      <dd>{current.toolCalls}</dd>
                    </div>
                    <div>
                      <dt>Entrada</dt>
                      <dd>{formatTokens(current.tokensIn)}</dd>
                    </div>
                    <div>
                      <dt>Salida</dt>
                      <dd>{formatTokens(current.tokensOut)}</dd>
                    </div>
                  </dl>
                  <h4 className="chat-subtitle">Qué está pasando en la oficina</h4>
                  <ul className="chat-steps">
                    {(detail?.messages ?? []).slice(0, 14).map((message) => (
                      <li key={message.id} className={`step-${message.kind}`}>
                        <span className="step-time">{clockOf(message.at)}</span>
                        <div className="step-body">
                          <span className="step-label">
                            {message.kind === 'tool'
                              ? `tool · ${message.label}`
                              : EVENT_LABEL[message.kind] ?? message.label}
                          </span>
                          {message.detail && <p>{message.detail}</p>}
                        </div>
                      </li>
                    ))}
                    {detailLoading && <li className="step-empty">Cargando chat…</li>}
                    {!detailLoading && (detail?.messages.length ?? 0) === 0 && (
                      <li className="step-empty">Sin mensajes todavía.</li>
                    )}
                  </ul>
                </aside>
              )
            )}
          </div>
        </section>

        <section className="stats" aria-label="Resumen del sistema">
          {STATS.map((stat) => (
            <div className="stat" key={stat.label}>
              <strong>{stat.value}</strong>
              <span>{stat.label}</span>
            </div>
          ))}
          <div className="stat stat-accent">
            <strong>24/7</strong>
            <span>gateway activo</span>
          </div>
        </section>

        <section className="section live-section" id="vivo">
          <div className="section-head live-head">
            <span className="eyebrow">00 · Telemetría en vivo</span>
            <h2>La red, ahora mismo.</h2>
            <p>
              Lectura directa de la base de estado y del gateway de Hermes. Cada
              tool call, delegación y respuesta aparece aquí sin recargar.
            </p>
            <div className="live-status">
              <span className={`live-chip${online ? ' is-on' : ''}`}>
                <span className="pulse-dot" />
                {online ? 'EN VIVO' : 'SIN BRIDGE'}
              </span>
              {snapshot && (
                <span className="live-meta">
                  pid {snapshot.gateway.pid ?? '—'} · telegram{' '}
                  {snapshot.gateway.telegram} · {snapshot.activeSessions.length}{' '}
                  activas · hace {timeAgo(snapshot.generatedAt)}
                </span>
              )}
            </div>
          </div>

          {!snapshot || !current ? (
            <div className="live-offline">
              <h3>Bridge local apagado</h3>
              <p>
                Levanta la telemetría con{' '}
                <code>powershell -File agency/start-live.ps1</code>. La red 3D y
                las secciones seguirán visibles en modo estático.
              </p>
              {error && <code>{error}</code>}
            </div>
          ) : (
            <div className="live-grid">
              <article
                className="live-card live-now"
                style={{ ['--node-color' as string]: nodeColor(current.node) }}
              >
                <div className="live-card-head">
                  <h3>En el núcleo</h3>
                  <span>{current.source}</span>
                </div>
                <h4 className="live-title">{current.title}</h4>
                <div className="live-tags">
                  <code>{current.model}</code>
                  <span>{current.role}</span>
                  {current.active && <span className="live-working">trabajando</span>}
                </div>
                <p className="live-activity">
                  {current.activity ||
                    (current.active ? 'procesando…' : 'sin actividad reciente')}
                </p>
                <dl className="live-metrics">
                  <div>
                    <dt>Mensajes</dt>
                    <dd>{current.messages}</dd>
                  </div>
                  <div>
                    <dt>Tools</dt>
                    <dd>{current.toolCalls}</dd>
                  </div>
                  <div>
                    <dt>Entrada</dt>
                    <dd>{formatTokens(current.tokensIn)}</dd>
                  </div>
                  <div>
                    <dt>Salida</dt>
                    <dd>{formatTokens(current.tokensOut)}</dd>
                  </div>
                </dl>
                <span className="live-time">
                  última señal hace {timeAgo(current.lastAt)}
                </span>
              </article>

              <article className="live-card live-nodes">
                <div className="live-card-head">
                  <h3>Estado por IA</h3>
                  <span>{snapshot.gateway.activeAgents} agents</span>
                </div>
                <ul className="live-node-list">
                  {trackedNodes.map((node) => {
                    const state = snapshot.activity[node.id]
                    const active = Boolean(state?.active)
                    return (
                      <li
                        key={node.id}
                        style={{ ['--node-color' as string]: node.color }}
                      >
                        <span className={`live-node-dot${active ? ' is-active' : ''}`} />
                        <span className="live-node-name">{node.label}</span>
                        <span className="live-node-tool">
                          {active ? state?.lastTool || 'trabajando' : 'idle'}
                        </span>
                        <span className="live-node-events">{state?.events ?? 0}</span>
                      </li>
                    )
                  })}
                </ul>
              </article>

              <article className="live-card live-feed">
                <div className="live-card-head">
                  <h3>Actividad</h3>
                  <span>{feed.length} eventos</span>
                </div>
                <ul>
                  {feed.map((event) => (
                    <li key={event.id} className={`feed-${event.kind}`}>
                      <span className="feed-time">{clockOf(event.at)}</span>
                      <span
                        className="feed-role"
                        style={{ ['--node-color' as string]: nodeColor(event.node) }}
                      >
                        {event.role}
                      </span>
                      <div className="feed-body">
                        <span className="feed-label">
                          {event.kind === 'tool'
                            ? `tool · ${event.label}`
                            : EVENT_LABEL[event.kind] ?? event.kind}
                        </span>
                        {event.detail && <p>{event.detail}</p>}
                      </div>
                    </li>
                  ))}
                  {feed.length === 0 && (
                    <li className="feed-empty">Sin eventos todavía.</li>
                  )}
                </ul>
              </article>

              <div className="live-side">
                <article className="live-card">
                  <div className="live-card-head">
                    <h3>Delegaciones</h3>
                    <span>{delegations.length}</span>
                  </div>
                  <ul className="live-delegations">
                    {delegations.map((item) => (
                      <li key={item.id}>
                        <span className={`deleg-state state-${item.state}`}>
                          {item.state}
                        </span>
                        <p>{item.goal || item.id}</p>
                        <span className="deleg-meta">
                          {item.goals ? `${item.goals} metas · ` : ''}hace{' '}
                          {timeAgo(item.updatedAt)}
                        </span>
                      </li>
                    ))}
                    {delegations.length === 0 && (
                      <li className="feed-empty">Sin delegaciones.</li>
                    )}
                  </ul>
                </article>

                <article className="live-card">
                  <div className="live-card-head">
                    <h3>Consumo por modelo</h3>
                    <span>{usage.length}</span>
                  </div>
                  <ul className="live-usage">
                    {usage.map((item) => {
                      const total = Math.max(
                        ...usage.map((row) => row.tokensIn + row.tokensOut),
                        1,
                      )
                      const width = Math.round(
                        ((item.tokensIn + item.tokensOut) / total) * 100,
                      )
                      return (
                        <li
                          key={item.model}
                          style={{ ['--node-color' as string]: nodeColor(item.node) }}
                        >
                          <div className="usage-top">
                            <code>{item.model}</code>
                            <span>{formatTokens(item.tokensIn + item.tokensOut)} tok</span>
                          </div>
                          <div className="usage-bar">
                            <span style={{ width: `${width}%` }} />
                          </div>
                          <span className="usage-meta">
                            {item.calls} llamadas · {item.role} · hace{' '}
                            {timeAgo(item.lastAt)}
                          </span>
                        </li>
                      )
                    })}
                  </ul>
                </article>
              </div>
            </div>
          )}
        </section>

        <section className="section" id="proveedores">
          <div className="section-head">
            <span className="eyebrow">01 · Infraestructura</span>
            <h2>Dos proveedores, un solo cerebro.</h2>
            <p>
              El núcleo corre sobre OpenAI Codex y delega el trabajo pesado a
              modelos gratuitos de Nous Portal.
            </p>
          </div>

          <div className="provider-grid">
            {PROVIDERS.map((provider) => (
              <article
                className="provider-card"
                key={provider.id}
                style={{ ['--node-color' as string]: provider.color }}
              >
                <div className="provider-top">
                  <span className="provider-dot" />
                  <span className="provider-badge">{provider.badge}</span>
                </div>
                <h3>{provider.label}</h3>
                <p className="provider-role">{provider.role}</p>
                <code>{provider.model}</code>
                <p className="provider-detail">{provider.detail}</p>
              </article>
            ))}
          </div>
        </section>

        <section className="section" id="agentes">
          <div className="section-head">
            <span className="eyebrow">02 · Delegación</span>
            <h2>Cuatro especialistas bajo demanda.</h2>
            <p>
              Hermes no improvisa: elige el perfil correcto para cada tarea y
              puede correr hasta tres en paralelo.
            </p>
          </div>

          <div className="agent-grid">
            {AGENTS.map((agent, index) => (
              <article
                className="agent-card"
                key={agent.id}
                style={{ ['--node-color' as string]: agent.color }}
              >
                <div className="agent-top">
                  <span className="agent-index">0{index + 1}</span>
                  <span className="agent-badge">{agent.badge}</span>
                </div>
                <h3>{agent.label}</h3>
                <p className="agent-role">{agent.role}</p>
                <code className="agent-model">{agent.model}</code>
                <p className="agent-detail">{agent.detail}</p>
              </article>
            ))}
          </div>
        </section>

        <section className="section" id="flujo">
          <div className="section-head">
            <span className="eyebrow">03 · Orquestación</span>
            <h2>De la petición al resultado.</h2>
            <p>Un único pipeline, cinco etapas y evidencia verificable en cada paso.</p>
          </div>

          <ol className="pipeline">
            {PIPELINE.map((item, index) => (
              <li className="pipeline-step" key={item.step}>
                <span className="pipeline-step-number">{item.step}</span>
                <h3>{item.title}</h3>
                <p>{item.text}</p>
                {index < PIPELINE.length - 1 && (
                  <span className="pipeline-connector" aria-hidden="true" />
                )}
              </li>
            ))}
          </ol>
        </section>

        <section className="section" id="canales">
          <div className="section-head">
            <span className="eyebrow">04 · Superficies</span>
            <h2>Donde tú estés, la red responde.</h2>
            <p>
              Conversación por Telegram y ejecución real mediante herramientas
              controladas en la máquina.
            </p>
          </div>

          <div className="surface-grid">
            {CHANNELS.map((channel) => (
              <article
                className="surface-card"
                key={channel.id}
                style={{ ['--node-color' as string]: channel.color }}
              >
                <span className="surface-badge">{channel.badge}</span>
                <h3>{channel.label}</h3>
                <p>{channel.detail}</p>
                <code>{channel.model}</code>
              </article>
            ))}

            <article
              className="surface-card surface-tools"
              style={{ ['--node-color' as string]: TOOLBOX.color }}
            >
              <span className="surface-badge">{TOOLBOX.badge}</span>
              <h3>{TOOLBOX.label}</h3>
              <p>{TOOLBOX.detail}</p>
              <div className="tool-chips">
                {TOOLS.map((tool) => (
                  <span className="tool-chip" key={tool}>
                    {tool}
                  </span>
                ))}
              </div>
            </article>
          </div>
        </section>

        <section className="cta">
          <span className="eyebrow">NEXUS / agency</span>
          <h2>¿Construimos la próxima red?</h2>
          <p>
            Una agencia no es una lista de modelos. Es la orquestación entre
            ellos. Hermes ya está en línea.
          </p>
          <a className="btn btn-primary" href="#red">
            Volver a la oficina
          </a>
        </section>
      </main>

      <footer className="footer">
        <span>NEXUS · Agencia de IA</span>
        <span className="footer-sep">/</span>
        <span>Orquestado por Hermes</span>
        <span className="footer-right">gpt-6-sol + Nous Portal</span>
      </footer>
    </div>
  )
}
