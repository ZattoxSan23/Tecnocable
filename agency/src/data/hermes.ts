export type NodeKind = 'core' | 'provider' | 'agent' | 'channel' | 'toolbox'

export interface HermesNode {
  id: string
  label: string
  kind: NodeKind
  color: string
  orbit: number
  angle: number
  y: number
  model?: string
  role?: string
  detail: string
  badge?: string
}

export const CORE: HermesNode = {
  id: 'core',
  label: 'Hermes Core',
  kind: 'core',
  color: '#22d3ee',
  orbit: 0,
  angle: 0,
  y: 0,
  model: 'gpt-6-sol',
  role: 'Orquestador principal',
  detail:
    'Recibe la petición, decide qué agente o herramienta usar y compone la respuesta final. Modelo principal vía OpenAI Codex.',
  badge: 'online',
}

export const PROVIDERS: HermesNode[] = [
  {
    id: 'nous',
    label: 'Nous Portal',
    kind: 'provider',
    color: '#a855f7',
    orbit: 3.3,
    angle: -2.35,
    y: 1.5,
    model: '4 modelos :free',
    role: 'Proveedor de subagentes',
    detail:
      'Alimenta a los agentes de delegación con modelos gratuitos de Nous: stepfun, tencent, meituan y upstage.',
    badge: '4 modelos',
  },
  {
    id: 'codex',
    label: 'OpenAI Codex',
    kind: 'provider',
    color: '#22d3ee',
    orbit: 3.3,
    angle: Math.PI - 0.7,
    y: -0.75,
    model: 'gpt-6-sol',
    role: 'Modelo principal',
    detail:
      'Proveedor del núcleo de Hermes. Ejecuta razonamiento, código y coordinación con reasoning effort medium.',
    badge: 'principal',
  },
]

export const AGENTS: HermesNode[] = [
  {
    id: 'architect',
    label: 'Architect',
    kind: 'agent',
    color: '#f43fce',
    orbit: 4.4,
    angle: -1.15,
    y: 0.7,
    model: 'tencent/hy4-flash:free',
    role: 'Planificación y arquitectura',
    detail:
      'Diseña planes, decisiones técnicas y evaluación de riesgos antes de tocar el código.',
    badge: 'medium',
  },
  {
    id: 'research',
    label: 'Research',
    kind: 'agent',
    color: '#8b5cf6',
    orbit: 4.4,
    angle: -2.2,
    y: -0.3,
    model: 'meituan/longcat-2.5:free',
    role: 'Investigación técnica',
    detail:
      'Compara tecnologías, busca soluciones y reúne evidencia para fundamentar decisiones.',
    badge: 'medium',
  },
  {
    id: 'fast',
    label: 'Fast',
    kind: 'agent',
    color: '#e879f9',
    orbit: 4.4,
    angle: 0.6,
    y: -0.5,
    model: 'stepfun/step-3.7-flash:free',
    role: 'Respuesta rápida',
    detail:
      'Agente por defecto para tareas cortas y económicas. Bajo consumo y baja latencia.',
    badge: 'low',
  },
  {
    id: 'reviewer',
    label: 'Reviewer',
    kind: 'agent',
    color: '#c084fc',
    orbit: 4.4,
    angle: 2.35,
    y: 0.6,
    model: 'upstage/solar-mini4:free',
    role: 'Revisión y seguridad',
    detail:
      'Revisa código, detecta errores, evalúa parches y vigila riesgos de seguridad.',
    badge: 'low',
  },
]

export const CHANNELS: HermesNode[] = [
  {
    id: 'telegram',
    label: 'Telegram',
    kind: 'channel',
    color: '#a3e635',
    orbit: 5.2,
    angle: 1.5,
    y: -0.2,
    model: '@hermes_4s57hvji7tpbwk6u_bot',
    role: 'Canal conversacional',
    detail:
      'Gateway en modo polling. Responde mensajes directos del operador y dispara tareas de Hermes.',
    badge: 'conectado',
  },
]

export const TOOLBOX: HermesNode = {
  id: 'toolbox',
  label: 'Toolbox',
  kind: 'toolbox',
  color: '#fbbf24',
  orbit: 5.7,
  angle: 3.6,
  y: 1.0,
  model: '15 toolsets',
  role: 'Herramientas del agente',
  detail:
    'Navegador, terminal, archivos, visión, web, memoria, delegación, cron, computer use y más.',
  badge: '15 activos',
}

export const NODES: HermesNode[] = [CORE, ...PROVIDERS, ...AGENTS, ...CHANNELS, TOOLBOX]

export interface Edge {
  from: string
  to: string
  color: string
}

export const EDGES: Edge[] = [
  ...PROVIDERS.map((node) => ({ from: CORE.id, to: node.id, color: node.color })),
  ...AGENTS.map((node) => ({ from: CORE.id, to: node.id, color: node.color })),
  ...CHANNELS.map((node) => ({ from: CORE.id, to: node.id, color: node.color })),
  { from: CORE.id, to: TOOLBOX.id, color: TOOLBOX.color },
  ...AGENTS.map((node) => ({ from: 'nous', to: node.id, color: '#a855f7' })),
]

export const STATS = [
  { value: '2', label: 'proveedores' },
  { value: '5', label: 'modelos' },
  { value: '4+1', label: 'agentes' },
  { value: '15', label: 'herramientas' },
  { value: '1', label: 'canal' },
]

export const TOOLS = [
  'browser',
  'terminal',
  'file',
  'vision',
  'web',
  'memory',
  'delegation',
  'cronjob',
  'computer_use',
  'code_execution',
  'skills',
  'session_search',
  'todo',
  'clarify',
  'connections',
]

export const PIPELINE = [
  {
    step: '01',
    title: 'Entra la petición',
    text: 'Desde la CLI o Telegram. Hermes normaliza la intención y el contexto.',
  },
  {
    step: '02',
    title: 'Hermes decide',
    text: 'gpt-6-sol elige ruta: responder directo, investigar, planificar o revisar.',
  },
  {
    step: '03',
    title: 'Delegación',
    text: 'Hasta 3 subagentes en paralelo (architect, research, fast, reviewer) sobre Nous.',
  },
  {
    step: '04',
    title: 'Herramientas',
    text: 'Terminal, navegador, archivos y visión ejecutan el trabajo real.',
  },
  {
    step: '05',
    title: 'Respuesta',
    text: 'Hermes consolida evidencia, valida y entrega el resultado al operador.',
  },
]

export const KIND_LABEL: Record<NodeKind, string> = {
  core: 'Núcleo',
  provider: 'Proveedor',
  agent: 'Subagente',
  channel: 'Canal',
  toolbox: 'Herramientas',
}
