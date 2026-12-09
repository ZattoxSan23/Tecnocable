import { useEffect, useRef, useState } from 'react'

export interface LiveActivity {
  active: boolean
  lastTool?: string | null
  lastAt?: number | null
  events?: number
}

export interface LiveGateway {
  online: boolean
  state: string
  pid: number | null
  telegram: string
  activeAgents: number
  updatedAt: string | null
  heartbeatAt: number | null
}

export interface LiveSession {
  id: string
  source: string
  title: string
  model: string
  node: string
  role: string
  messages: number
  toolCalls: number
  tokensIn: number
  tokensOut: number
  parentId: string | null
  lastAt: number
  activity: string
  active: boolean
}

export interface LiveEvent {
  id: string
  sessionId: string
  node: string
  role: string
  kind: 'prompt' | 'reply' | 'thinking' | 'tool' | 'system'
  label: string
  tool: string | null
  detail: string
  at: number
}

export interface LiveDelegation {
  id: string
  state: string
  goal: string
  goals: number
  parentId: string | null
  dispatchedAt: number
  completedAt: number | null
  updatedAt: number
}

export interface LiveUsage {
  model: string
  node: string
  role: string
  calls: number
  tokensIn: number
  tokensOut: number
  lastAt: number
}

export interface LiveSnapshot {
  generatedAt: number
  gateway: LiveGateway
  sessions: LiveSession[]
  activeSessions: LiveSession[]
  events: LiveEvent[]
  delegations: LiveDelegation[]
  usage: LiveUsage[]
  activity: Record<string, LiveActivity>
}

export interface SessionMessage {
  id: string
  kind: 'prompt' | 'reply' | 'thinking' | 'tool' | 'system'
  label: string
  tool: string | null
  detail: string
  at: number
  tokens: number | null
}

export interface SessionDetail {
  session: LiveSession
  messages: SessionMessage[]
}

const LIVE_BASE =
  (import.meta.env.VITE_HERMES_LIVE_URL as string | undefined) ??
  'http://127.0.0.1:8790'

export function useHermesLive() {
  const [snapshot, setSnapshot] = useState<LiveSnapshot | null>(null)
  const [connected, setConnected] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const retryRef = useRef<number | null>(null)

  useEffect(() => {
    let source: EventSource | null = null
    let cancelled = false

    const connect = () => {
      if (cancelled) return
      source = new EventSource(`${LIVE_BASE}/api/events`)

      source.onopen = () => {
        setConnected(true)
        setError(null)
      }

      source.addEventListener('snapshot', (event) => {
        try {
          const data = JSON.parse((event as MessageEvent).data) as LiveSnapshot
          setSnapshot(data)
          setConnected(true)
          setError(null)
        } catch {
          setError('respuesta inválida del bridge')
        }
      })

      source.onerror = () => {
        setConnected(false)
        setError('bridge local no disponible')
        source?.close()
        if (!cancelled) {
          retryRef.current = window.setTimeout(connect, 2500)
        }
      }
    }

    connect()

    return () => {
      cancelled = true
      source?.close()
      if (retryRef.current) window.clearTimeout(retryRef.current)
    }
  }, [])

  return { snapshot, connected, error }
}

export function useSessionDetail(sessionId: string | null) {
  const [detail, setDetail] = useState<SessionDetail | null>(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!sessionId) {
      setDetail(null)
      return
    }

    let cancelled = false
    setLoading(true)

    const load = async () => {
      try {
        const response = await fetch(
          `${LIVE_BASE}/api/session?id=${encodeURIComponent(sessionId)}`,
        )
        if (!response.ok) throw new Error(`HTTP ${response.status}`)
        const data = (await response.json()) as SessionDetail
        if (!cancelled) setDetail(data)
      } catch {
        if (!cancelled) setDetail(null)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }

    load()
    const timer = window.setInterval(load, 4000)

    return () => {
      cancelled = true
      window.clearInterval(timer)
    }
  }, [sessionId])

  return { detail, loading }
}

export function formatTokens(value: number): string {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}k`
  return String(value)
}

export function timeAgo(epoch: number | null | undefined): string {
  if (!epoch) return '—'
  const seconds = Math.max(0, Date.now() / 1000 - epoch)
  if (seconds < 60) return `${Math.round(seconds)}s`
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`
  if (seconds < 86400) return `${Math.round(seconds / 3600)}h`
  return `${Math.round(seconds / 86400)}d`
}

export function clockOf(epoch: number | null | undefined): string {
  if (!epoch) return '--:--:--'
  return new Date(epoch * 1000).toLocaleTimeString('es-MX', {
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}
