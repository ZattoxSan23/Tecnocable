import { useEffect, useMemo, useRef, useState } from 'react'
import { Canvas, useFrame, type ThreeEvent } from '@react-three/fiber'
import { Grid, OrbitControls } from '@react-three/drei'
import { Bloom, EffectComposer } from '@react-three/postprocessing'
import * as THREE from 'three'

export interface SceneAgent {
  id: string
  label: string
  role: string
  model: string
  color: string
  active: boolean
  tool?: string | null
}

interface OfficeSceneProps {
  title: string
  source: string
  status: string
  agents: SceneAgent[]
  selectedAgentId: string | null
  onSelectAgent: (id: string | null) => void
}

interface Spot {
  home: [number, number]
  deliver: [number, number]
  roam: [number, number]
  homeRot: number
  deliverRot: number
}

const SPOTS: Record<string, Spot> = {
  core: {
    home: [0, -6.0],
    deliver: [0, -3.0],
    roam: [-2.6, -6.5],
    homeRot: 0,
    deliverRot: 0,
  },
  architect: {
    home: [-6.4, -1.0],
    deliver: [-2.55, -1.0],
    roam: [-7.8, 2.0],
    homeRot: Math.PI / 2,
    deliverRot: Math.PI / 2,
  },
  research: {
    home: [6.4, -1.0],
    deliver: [2.55, -1.0],
    roam: [7.8, 2.0],
    homeRot: -Math.PI / 2,
    deliverRot: -Math.PI / 2,
  },
  fast: {
    home: [-4.4, 4.5],
    deliver: [-1.75, 1.5],
    roam: [-6.9, 6.3],
    homeRot: 2.46,
    deliverRot: 2.55,
  },
  reviewer: {
    home: [4.4, 4.5],
    deliver: [1.75, 1.5],
    roam: [6.9, 6.3],
    homeRot: -2.46,
    deliverRot: -2.55,
  },
}

const FALLBACK_SPOTS: Spot[] = [
  { home: [-5, -4], deliver: [-2, -1], roam: [-8, 1], homeRot: 0.6, deliverRot: Math.PI / 2 },
  { home: [5, -4], deliver: [2, -1], roam: [8, 1], homeRot: -0.6, deliverRot: -Math.PI / 2 },
  { home: [-6, 3], deliver: [-2, 1], roam: [-8, 6], homeRot: 2.4, deliverRot: 2.5 },
  { home: [6, 3], deliver: [2, 1], roam: [8, 6], homeRot: -2.4, deliverRot: -2.5 },
]

const SKIN_TONES = ['#f3cba5', '#d9a06a', '#b47a4d', '#f6d9bd', '#8d5a3b', '#e0b088']
const HAIR_COLORS = ['#141018', '#241a12', '#0e1420', '#2c2016', '#3a2418', '#0f0b09']
const TABLE: [number, number] = [0, -1]

function seedOf(value: string): number {
  let hash = 0
  for (let index = 0; index < value.length; index += 1) {
    hash = (hash * 31 + value.charCodeAt(index)) % 9973
  }
  return hash
}

function shortTitle(title: string, max = 30): string {
  if (title.length <= max) return title
  return `${title.slice(0, max - 1)}…`
}

function roundedRect(
  context: CanvasRenderingContext2D,
  x: number,
  y: number,
  width: number,
  height: number,
  radius: number,
) {
  const r = Math.min(radius, width / 2, height / 2)
  context.beginPath()
  context.moveTo(x + r, y)
  context.lineTo(x + width - r, y)
  context.quadraticCurveTo(x + width, y, x + width, y + r)
  context.lineTo(x + width, y + height - r)
  context.quadraticCurveTo(x + width, y + height, x + width - r, y + height)
  context.lineTo(x + r, y + height)
  context.quadraticCurveTo(x, y + height, x, y + height - r)
  context.lineTo(x, y + r)
  context.quadraticCurveTo(x, y, x + r, y)
  context.closePath()
}

function dampAngle(current: number, target: number, lambda: number, dt: number): number {
  const twoPi = Math.PI * 2
  let diff = THREE.MathUtils.euclideanModulo(target - current + Math.PI, twoPi) - Math.PI
  if (diff < -Math.PI) diff += twoPi
  return current + diff * (1 - Math.exp(-lambda * dt))
}

function useLabelTexture(label: string, color: string, subtitle?: string) {
  const texture = useMemo(() => {
    const dpr = 2
    const fontSize = 26
    const subSize = 16
    const padX = 16
    const padY = 10
    const canvas = document.createElement('canvas')
    const context = canvas.getContext('2d')!
    const font = `700 ${fontSize}px "Space Grotesk", "Segoe UI", sans-serif`
    const subFont = `500 ${subSize}px "JetBrains Mono", Consolas, monospace`

    context.font = font
    const labelWidth = context.measureText(label).width
    context.font = subFont
    const subWidth = subtitle ? context.measureText(subtitle).width : 0
    const width = Math.ceil(Math.max(labelWidth, subWidth) + padX * 2 + 16)
    const height = Math.ceil(fontSize + (subtitle ? subSize + 8 : 0) + padY * 2)

    canvas.width = width * dpr
    canvas.height = height * dpr
    context.scale(dpr, dpr)

    roundedRect(context, 0.5, 0.5, width - 1, height - 1, 9)
    context.fillStyle = 'rgba(5, 8, 18, 0.9)'
    context.fill()
    context.strokeStyle = color
    context.globalAlpha = 0.7
    context.stroke()
    context.globalAlpha = 1

    context.beginPath()
    context.arc(padX + 4, padY + fontSize / 2, 4, 0, Math.PI * 2)
    context.fillStyle = color
    context.fill()

    context.font = font
    context.fillStyle = '#f2f6ff'
    context.textBaseline = 'middle'
    context.fillText(label, padX + 14, padY + fontSize / 2 + 1)

    if (subtitle) {
      context.font = subFont
      context.fillStyle = '#9fb0d0'
      context.fillText(subtitle, padX + 14, padY + fontSize + 8)
    }

    const canvasTexture = new THREE.CanvasTexture(canvas)
    canvasTexture.colorSpace = THREE.SRGBColorSpace
    canvasTexture.anisotropy = 4
    return { canvasTexture, aspect: width / height }
  }, [label, color, subtitle])

  useEffect(() => () => texture.canvasTexture.dispose(), [texture])

  return texture
}

function useMonitorTexture(label: string, color: string, seed: number) {
  const texture = useMemo(() => {
    const width = 320
    const height = 180
    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    const context = canvas.getContext('2d')!

    context.fillStyle = '#040a15'
    context.fillRect(0, 0, width, height)

    context.fillStyle = color
    context.globalAlpha = 0.85
    context.fillRect(0, 0, width, 20)
    context.globalAlpha = 1

    context.font = '600 10px "JetBrains Mono", Consolas, monospace'
    context.fillStyle = '#04070f'
    context.fillText(label.toUpperCase().slice(0, 26), 9, 14)

    for (let row = 0; row < 7; row += 1) {
      const y = 34 + row * 19
      const tone = (seed + row * 37) % 4
      context.fillStyle =
        tone === 0 ? color : tone === 1 ? '#8be9fd' : tone === 2 ? '#c084fc' : '#7d8fb3'
      context.globalAlpha = tone === 0 ? 0.9 : 0.55
      const indent = 12 + ((seed + row * 13) % 26)
      const barWidth = 70 + ((seed + row * 53) % 180)
      context.fillRect(indent, y, barWidth, 4)
      context.globalAlpha = 0.45
      context.fillRect(indent + barWidth + 10, y, 20 + ((seed + row * 7) % 40), 4)
    }

    context.globalAlpha = 0.14
    for (let line = 0; line < height; line += 4) {
      context.fillStyle = '#ffffff'
      context.fillRect(0, line, width, 1)
    }
    context.globalAlpha = 1

    const canvasTexture = new THREE.CanvasTexture(canvas)
    canvasTexture.colorSpace = THREE.SRGBColorSpace
    canvasTexture.wrapS = THREE.RepeatWrapping
    canvasTexture.wrapT = THREE.RepeatWrapping
    return canvasTexture
  }, [label, color, seed])

  useEffect(() => () => texture.dispose(), [texture])

  return texture
}

function useWindowTexture(variant: number) {
  const texture = useMemo(() => {
    const width = 360
    const height = 220
    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    const context = canvas.getContext('2d')!

    const sky = context.createLinearGradient(0, 0, 0, height)
    sky.addColorStop(0, '#0d2244')
    sky.addColorStop(0.55, '#123258')
    sky.addColorStop(1, '#1a4776')
    context.fillStyle = sky
    context.fillRect(0, 0, width, height)

    for (let index = 0; index < 40; index += 1) {
      const x = (index * 97 + variant * 31) % width
      const y = (index * 53 + variant * 17) % (height * 0.5)
      context.fillStyle = index % 3 === 0 ? '#22d3ee' : '#93a0c2'
      context.globalAlpha = 0.35
      context.fillRect(x, y, 2, 2)
    }
    context.globalAlpha = 1

    for (let block = 0; block < 11; block += 1) {
      const buildingWidth = 26 + ((block * 23 + variant * 11) % 34)
      const buildingHeight = 60 + ((block * 47 + variant * 29) % 120)
      const x = block * 34 - 12
      const y = height - buildingHeight
      context.fillStyle = '#050b16'
      context.fillRect(x, y, buildingWidth, buildingHeight)

      for (let win = 0; win < 26; win += 1) {
        const wx = x + 4 + (win % 4) * 7
        const wy = y + 6 + Math.floor(win / 4) * 10
        if (wy > height - 6) continue
        const lit = (win + block + variant) % 4 !== 0
        context.fillStyle = lit ? (win % 5 === 0 ? '#f43fce' : '#7dd3fc') : '#0a1422'
        context.globalAlpha = lit ? 0.95 : 0.4
        context.fillRect(wx, wy, 3, 4)
      }
    }
    context.globalAlpha = 1

    const canvasTexture = new THREE.CanvasTexture(canvas)
    canvasTexture.colorSpace = THREE.SRGBColorSpace
    return canvasTexture
  }, [variant])

  useEffect(() => () => texture.dispose(), [texture])

  return texture
}

function useScreenTexture(title: string, status: string, activeCount: number) {
  const texture = useMemo(() => {
    const width = 1024
    const height = 420
    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    const context = canvas.getContext('2d')!

    const bg = context.createLinearGradient(0, 0, width, height)
    bg.addColorStop(0, '#04070f')
    bg.addColorStop(0.5, '#081426')
    bg.addColorStop(1, '#04070f')
    context.fillStyle = bg
    context.fillRect(0, 0, width, height)

    context.strokeStyle = 'rgba(34, 211, 238, 0.28)'
    context.lineWidth = 2
    for (let x = 0; x < width; x += 64) {
      context.beginPath()
      context.moveTo(x, 0)
      context.lineTo(x, height)
      context.stroke()
    }
    for (let y = 0; y < height; y += 64) {
      context.beginPath()
      context.moveTo(0, y)
      context.lineTo(width, y)
      context.stroke()
    }

    context.fillStyle = '#22d3ee'
    context.globalAlpha = 0.9
    context.fillRect(36, 34, 190, 4)
    context.globalAlpha = 1
    context.font = '600 22px "JetBrains Mono", Consolas, monospace'
    context.fillStyle = '#7dd3fc'
    context.fillText('CHAT EN VIVO · NEXUS', 36, 76)

    context.font = '700 52px "Space Grotesk", "Segoe UI", sans-serif'
    context.fillStyle = '#f2f6ff'
    context.fillText(shortTitle(title, 34), 36, 158)

    context.font = '500 26px "JetBrains Mono", Consolas, monospace'
    context.fillStyle = '#8be9fd'
    context.fillText(shortTitle(status, 48), 36, 218)

    context.font = '500 22px "JetBrains Mono", Consolas, monospace'
    context.fillStyle = activeCount > 0 ? '#a3e635' : '#7d8fb3'
    context.fillText(
      `${activeCount} señal${activeCount === 1 ? '' : 'es'} activa${
        activeCount === 1 ? '' : 's'
      } en la oficina`,
      36,
      282,
    )

    context.fillStyle = '#22d3ee'
    context.globalAlpha = 0.12
    for (let line = 0; line < height; line += 4) {
      context.fillRect(0, line, width, 1)
    }
    context.globalAlpha = 1

    context.strokeStyle = 'rgba(34, 211, 238, 0.6)'
    context.lineWidth = 4
    context.strokeRect(6, 6, width - 12, height - 12)

    const canvasTexture = new THREE.CanvasTexture(canvas)
    canvasTexture.colorSpace = THREE.SRGBColorSpace
    canvasTexture.anisotropy = 4
    return canvasTexture
  }, [title, status, activeCount])

  useEffect(() => () => texture.dispose(), [texture])

  return texture
}

interface DeskProps {
  agent: SceneAgent
  spot: Spot
  seed: number
}

function Desk({ agent, spot, seed }: DeskProps) {
  const color = agent.color
  const monitor = useMonitorTexture(agent.label, color, seed)
  const [fwdX, fwdZ] = [Math.sin(spot.homeRot), Math.cos(spot.homeRot)]
  const x = spot.home[0] + fwdX * 0.62
  const z = spot.home[1] + fwdZ * 0.62

  return (
    <group position={[x, 0, z]} rotation={[0, spot.homeRot, 0]}>
      <mesh position={[0, 0.72, 0]}>
        <boxGeometry args={[1.5, 0.08, 0.82]} />
        <meshStandardMaterial color="#1a2338" metalness={0.4} roughness={0.55} />
      </mesh>
      <mesh position={[0, 0.68, -0.34]}>
        <boxGeometry args={[1.5, 0.05, 0.05]} />
        <meshBasicMaterial color={color} transparent opacity={0.4} toneMapped={false} />
      </mesh>
      {[
        [-0.64, -0.3],
        [0.64, -0.3],
        [-0.64, 0.3],
        [0.64, 0.3],
      ].map(([lx, lz]) => (
        <mesh key={`${lx}-${lz}`} position={[lx, 0.35, lz]}>
          <boxGeometry args={[0.06, 0.68, 0.06]} />
          <meshStandardMaterial color="#111a2c" metalness={0.5} roughness={0.5} />
        </mesh>
      ))}

      <mesh position={[0, 1.02, 0.1]}>
        <boxGeometry args={[0.72, 0.44, 0.05]} />
        <meshStandardMaterial color="#080d18" metalness={0.6} roughness={0.35} />
      </mesh>
      <mesh position={[0, 1.02, 0.075]} rotation={[0, Math.PI, 0]}>
        <planeGeometry args={[0.64, 0.36]} />
        <meshBasicMaterial map={monitor} toneMapped={false} />
      </mesh>
      {agent.active && <MonitorScan color={color} />}
      <mesh position={[0, 0.78, 0.1]}>
        <cylinderGeometry args={[0.04, 0.07, 0.14, 10]} />
        <meshStandardMaterial color="#0b1220" metalness={0.6} roughness={0.4} />
      </mesh>

      <mesh position={[0, 0.765, -0.05]}>
        <boxGeometry args={[0.42, 0.02, 0.15]} />
        <meshStandardMaterial color="#0c1322" roughness={0.7} />
      </mesh>

      <pointLight color={color} intensity={agent.active ? 4.5 : 1.2} distance={2.4} position={[0, 1.15, 0.55]} />

      <group position={[0, 0, -0.42]}>
        <mesh position={[0, 0.44, 0]}>
          <boxGeometry args={[0.52, 0.07, 0.5]} />
          <meshStandardMaterial color="#0e1626" roughness={0.6} />
        </mesh>
        <mesh position={[0, 0.82, -0.26]}>
          <boxGeometry args={[0.52, 0.66, 0.07]} />
          <meshStandardMaterial color="#0e1626" roughness={0.6} />
        </mesh>
        <mesh position={[0, 0.22, 0]}>
          <cylinderGeometry args={[0.05, 0.08, 0.4, 10]} />
          <meshStandardMaterial color="#0a1020" metalness={0.6} roughness={0.4} />
        </mesh>
      </group>
    </group>
  )
}

function MonitorScan({ color }: { color: string }) {
  const scan = useRef<THREE.Mesh>(null)
  useFrame((frame) => {
    if (scan.current) {
      scan.current.position.y = 0.84 + ((frame.clock.elapsedTime * 0.16) % 0.34)
      const material = scan.current.material as THREE.MeshBasicMaterial
      material.opacity = 0.22 + Math.sin(frame.clock.elapsedTime * 4) * 0.08
    }
  })
  return (
    <mesh ref={scan} position={[0, 0.9, 0.048]} rotation={[0, Math.PI, 0]}>
      <planeGeometry args={[0.62, 0.018]} />
      <meshBasicMaterial color={color} transparent opacity={0.25} toneMapped={false} />
    </mesh>
  )
}

interface PersonProps {
  agent: SceneAgent
  spot: Spot
  seed: number
  selected: boolean
  onSelect: (id: string | null) => void
}

function Person({ agent, spot, seed, selected, onSelect }: PersonProps) {
  const color = agent.color
  const skin = SKIN_TONES[seed % SKIN_TONES.length]
  const hair = HAIR_COLORS[(seed + 2) % HAIR_COLORS.length]
  const [hovered, setHovered] = useState(false)
  const subtitle = agent.active
    ? `${agent.tool ? `tool · ${agent.tool}` : 'trabajando'}`
    : agent.role
  const label = useLabelTexture(agent.label, color, subtitle)

  const root = useRef<THREE.Group>(null)
  const upper = useRef<THREE.Group>(null)
  const legL = useRef<THREE.Group>(null)
  const legR = useRef<THREE.Group>(null)
  const armL = useRef<THREE.Group>(null)
  const armR = useRef<THREE.Group>(null)
  const head = useRef<THREE.Group>(null)
  const ring = useRef<THREE.Mesh>(null)
  const badge = useRef<THREE.Mesh>(null)

  const cur = useRef(new THREE.Vector3(spot.home[0], 0, spot.home[1]))
  const prev = useRef(new THREE.Vector3(spot.home[0], 0, spot.home[1]))
  const vel = useRef(new THREE.Vector3())
  const rot = useRef(spot.homeRot)
  const sit = useRef(0)

  useFrame((frame, delta) => {
    const dt = Math.min(delta, 0.05)
    const time = frame.clock.elapsedTime
    const phase = (seed % 100) * 0.1
    const active = agent.active
    const tool = (agent.tool ?? '').toLowerCase()
    const scanningTool = /browser|web|search|vision/.test(tool)
    const codingTool = /terminal|file|code_execution|python|computer_use/.test(tool)
    const checkingTool = /review|memory|session_search|todo/.test(tool)
    const researchMotion = agent.id === 'research' || scanningTool
    const reviewMotion = agent.id === 'reviewer' || checkingTool
    const planMotion = agent.id === 'architect' && !codingTool && !scanningTool

    const specialist = agent.id !== 'core'
    const targetArr = active
      ? specialist
        ? spot.home
        : spot.deliver
      : spot.home
    const targetX = targetArr[0]
    const targetZ = targetArr[1]

    prev.current.copy(cur.current)
    cur.current.x = THREE.MathUtils.damp(cur.current.x, targetX, 2.1, dt)
    cur.current.z = THREE.MathUtils.damp(cur.current.z, targetZ, 2.1, dt)
    vel.current.subVectors(cur.current, prev.current).divideScalar(Math.max(dt, 1e-4))

    const speed = Math.hypot(vel.current.x, vel.current.z)
    const distHome = Math.hypot(cur.current.x - spot.home[0], cur.current.z - spot.home[1])
    const distDeliver = Math.hypot(
      cur.current.x - spot.deliver[0],
      cur.current.z - spot.deliver[1],
    )
    const walking = speed > 0.25
    const seated = (specialist || !active) && distHome < 0.28

    let targetRot: number
    if (walking) {
      targetRot = Math.atan2(vel.current.x, vel.current.z)
    } else if (active && (!specialist && distDeliver < 0.35)) {
      targetRot = spot.deliverRot
    } else {
      targetRot = spot.homeRot
    }
    rot.current = dampAngle(rot.current, targetRot, walking ? 7 : 3.2, dt)

    sit.current = THREE.MathUtils.damp(sit.current, seated ? 1 : 0, 5, dt)
    const walkAmount = THREE.MathUtils.clamp(speed / 1.8, 0, 1)
    const swing = Math.sin(time * 8.5 + phase) * 0.5 * walkAmount
    const typing = active && (specialist ? distHome < 0.5 : distDeliver < 0.5) ? 1 : 0
    const typeRate = agent.id === 'fast' ? 15 : agent.id === 'reviewer' ? 5 : 9
    const gesture = Math.sin(time * (agent.id === 'architect' ? 1.15 : 0.72) + phase)

    if (root.current) {
      root.current.position.set(
        cur.current.x,
        Math.abs(Math.sin(time * 8.5 + phase)) * 0.025 * walkAmount,
        cur.current.z,
      )
      root.current.rotation.y = rot.current
    }
    if (upper.current) {
      upper.current.position.y = 0.62 - 0.17 * sit.current
      const lean = reviewMotion ? -0.09 : researchMotion ? -0.04 : 0
      upper.current.rotation.x = walkAmount * 0.06 + lean * typing
      upper.current.rotation.z = planMotion ? gesture * 0.035 * typing : 0
    }
    if (legL.current) {
      legL.current.rotation.x = sit.current * 1.32 + swing
    }
    if (legR.current) {
      legR.current.rotation.x = sit.current * 1.32 - swing
    }
    if (armL.current) {
      const workMotion = planMotion
        ? Math.max(0, gesture) * 0.8
        : researchMotion
          ? Math.sin(time * 1.25 + phase) * 0.12
          : Math.sin(time * typeRate + phase) * (agent.id === 'fast' || codingTool ? 0.3 : 0.18)
      armL.current.rotation.x = -0.5 - sit.current * 0.45 + swing * 0.7 + workMotion * typing
      armL.current.rotation.z = planMotion ? -0.38 * typing : -0.2
    }
    if (armR.current) {
      const checkingMotion = reviewMotion ? Math.sin(time * 1.8 + phase) * 0.15 : 0
      armR.current.rotation.x = -0.5 - sit.current * 0.45 - swing * 0.7 + Math.sin(time * typeRate + phase + Math.PI) * (agent.id === 'fast' || codingTool ? 0.3 : 0.18) * typing + checkingMotion * typing
      armR.current.rotation.z = planMotion ? 0.34 * typing : 0.2
    }
    if (head.current) {
      const scan = researchMotion ? Math.sin(time * 1.35 + phase) * 0.38 : 0
      const inspect = reviewMotion ? Math.sin(time * 1.8 + phase) * 0.12 : 0
      head.current.rotation.y = Math.sin(time * 0.6 + phase) * (active ? 0.18 : 0.1) + (scan + inspect) * typing
      head.current.rotation.x = active
        ? -0.06 + Math.sin(time * 2.2 + phase) * 0.05
        : Math.sin(time * 0.9 + phase) * 0.04
    }
    if (badge.current) {
      const pulse = active ? 0.72 + (Math.sin(time * 3.4 + phase) + 1) * 0.14 : 0.18
      ;(badge.current.material as THREE.MeshBasicMaterial).opacity = pulse
    }
    if (ring.current) {
      ring.current.rotation.z = time * 0.7
      const pulse = 1 + Math.sin(time * 3 + phase) * 0.08
      ring.current.scale.setScalar(selected ? pulse : 1)
    }
  })

  const handleClick = (event: ThreeEvent<MouseEvent>) => {
    event.stopPropagation()
    onSelect(agent.id)
  }
  const handleOver = (event: ThreeEvent<PointerEvent>) => {
    event.stopPropagation()
    setHovered(true)
    document.body.style.cursor = 'pointer'
  }
  const handleOut = () => {
    setHovered(false)
    document.body.style.cursor = 'auto'
  }

  return (
    <group ref={root} position={[spot.home[0], 0, spot.home[1]]} rotation={[0, spot.homeRot, 0]}>
      <mesh ref={ring} position={[0, 0.02, 0.1]} rotation={[-Math.PI / 2, 0, 0]}>
        <ringGeometry args={[0.44, 0.5, 44]} />
        <meshBasicMaterial
          color={color}
          transparent
          opacity={selected ? 0.95 : hovered || agent.active ? 0.5 : 0.16}
          toneMapped={false}
        />
      </mesh>

      <group ref={legL} position={[-0.11, 0.62, 0]}>
        <mesh position={[0, -0.24, 0]}>
          <capsuleGeometry args={[0.075, 0.32, 4, 8]} />
          <meshStandardMaterial color="#1b2436" roughness={0.7} />
        </mesh>
        <mesh position={[0, -0.46, 0.07]}>
          <boxGeometry args={[0.13, 0.07, 0.24]} />
          <meshStandardMaterial color="#0b111d" roughness={0.6} />
        </mesh>
      </group>
      <group ref={legR} position={[0.11, 0.62, 0]}>
        <mesh position={[0, -0.24, 0]}>
          <capsuleGeometry args={[0.075, 0.32, 4, 8]} />
          <meshStandardMaterial color="#1b2436" roughness={0.7} />
        </mesh>
        <mesh position={[0, -0.46, 0.07]}>
          <boxGeometry args={[0.13, 0.07, 0.24]} />
          <meshStandardMaterial color="#0b111d" roughness={0.6} />
        </mesh>
      </group>

      <group ref={upper} position={[0, 0.62, 0]}>
        <mesh position={[0, 0.38, 0]}>
          <capsuleGeometry args={[0.19, 0.3, 6, 12]} />
          <meshStandardMaterial color="#232e4a" roughness={0.55} />
        </mesh>
        <mesh position={[0, 0.44, 0.17]}>
          <boxGeometry args={[0.08, 0.28, 0.03]} />
          <meshStandardMaterial color={color} emissive={color} emissiveIntensity={0.8} toneMapped={false} />
        </mesh>

        <group ref={armL} position={[-0.24, 0.5, 0]}>
          <mesh position={[0, -0.16, 0.08]} rotation={[0.25, 0, 0]}>
            <capsuleGeometry args={[0.06, 0.2, 4, 8]} />
            <meshStandardMaterial color="#232e4a" roughness={0.6} />
          </mesh>
          <mesh position={[0, -0.3, 0.2]}>
            <sphereGeometry args={[0.055, 8, 8]} />
            <meshStandardMaterial color={skin} roughness={0.75} />
          </mesh>
        </group>
        <group ref={armR} position={[0.24, 0.5, 0]}>
          <mesh position={[0, -0.16, 0.08]} rotation={[0.25, 0, 0]}>
            <capsuleGeometry args={[0.06, 0.2, 4, 8]} />
            <meshStandardMaterial color="#232e4a" roughness={0.6} />
          </mesh>
          <mesh position={[0, -0.3, 0.2]}>
            <sphereGeometry args={[0.055, 8, 8]} />
            <meshStandardMaterial color={skin} roughness={0.75} />
          </mesh>
        </group>

        <group ref={head} position={[0, 0.95, 0]}>
          <mesh onClick={handleClick} onPointerOver={handleOver} onPointerOut={handleOut}>
            <sphereGeometry args={[0.2, 18, 18]} />
            <meshStandardMaterial color={skin} roughness={0.65} />
          </mesh>
          <mesh position={[0, 0.09, -0.02]} scale={[1.06, 0.62, 1.06]}>
            <sphereGeometry args={[0.2, 14, 14]} />
            <meshStandardMaterial color={hair} roughness={0.85} />
          </mesh>
          <mesh position={[-0.07, 0.02, 0.185]}>
            <sphereGeometry args={[0.02, 8, 8]} />
            <meshBasicMaterial color="#0a0f1c" />
          </mesh>
          <mesh position={[0.07, 0.02, 0.185]}>
            <sphereGeometry args={[0.02, 8, 8]} />
            <meshBasicMaterial color="#0a0f1c" />
          </mesh>
          <mesh position={[0, -0.07, 0.18]}>
            <boxGeometry args={[0.055, 0.012, 0.01]} />
            <meshBasicMaterial color="#8a5b52" />
          </mesh>
          <mesh
            onClick={handleClick}
            onPointerOver={handleOver}
            onPointerOut={handleOut}
            visible={false}
          >
            <sphereGeometry args={[0.38, 10, 10]} />
            <meshBasicMaterial transparent opacity={0} />
          </mesh>
        </group>

        <mesh ref={badge} position={[0, 1.55, 0]} rotation={[Math.PI / 2, 0, 0]}>
          <torusGeometry args={[0.26, 0.012, 6, 40]} />
          <meshBasicMaterial color={color} transparent opacity={agent.active ? 0.85 : 0.18} toneMapped={false} />
        </mesh>
      </group>

      <sprite
        position={[0, 2.0, 0.1]}
        scale={[0.34 * label.aspect, 0.34, 1]}
        onClick={handleClick}
        onPointerOver={handleOver}
        onPointerOut={handleOut}
      >
        <spriteMaterial map={label.canvasTexture} transparent depthWrite={false} toneMapped={false} />
      </sprite>
    </group>
  )
}

function dataPoint(from: [number, number], to: [number, number], t: number): THREE.Vector3 {
  const x = THREE.MathUtils.lerp(from[0], to[0], t)
  const z = THREE.MathUtils.lerp(from[1], to[1], t)
  const y = 1.3 + Math.sin(Math.PI * t) * 1.5
  return new THREE.Vector3(x, y, z)
}

function DataPacket({
  from,
  to,
  color,
  offset,
  speed = 0.5,
  size = 0.075,
}: {
  from: [number, number]
  to: [number, number]
  color: string
  offset: number
  speed?: number
  size?: number
}) {
  const ref = useRef<THREE.Mesh>(null)
  useFrame((frame) => {
    const t = (frame.clock.elapsedTime * speed + offset) % 1
    const point = dataPoint(from, to, t)
    if (ref.current) {
      ref.current.position.copy(point)
      ref.current.scale.setScalar(0.45 + Math.sin(Math.PI * t) * 0.8)
    }
  })
  return (
    <mesh ref={ref}>
      <sphereGeometry args={[size, 10, 10]} />
      <meshBasicMaterial color={color} toneMapped={false} />
    </mesh>
  )
}

function DataFlow({ agent, spot }: { agent: SceneAgent; spot: Spot }) {
  if (agent.id === 'core' || !agent.active) return null
  const count = 5
  const from = spot.home
  return (
    <group>
      {Array.from({ length: count }).map((_, index) => (
        <DataPacket
          key={`on-${index}`}
          from={from}
          to={SPOTS.core.deliver}
          color={agent.color}
          offset={index / count}
          speed={0.55}
          size={0.08}
        />
      ))}
    </group>
  )
}

function CoreDispatch({ agents }: { agents: SceneAgent[] }) {
  const core = agents.find((agent) => agent.id === 'core')
  const specialists = agents.filter(
    (agent) => agent.id !== 'core' && SPOTS[agent.id] && agent.active,
  )
  if (!core?.active || specialists.length === 0) return null
  return (
    <group>
      {specialists.map((agent, index) => (
        <DataPacket
          key={agent.id}
          from={SPOTS.core.deliver}
          to={SPOTS[agent.id].home}
          color={agent.color}
          offset={index * 0.25}
          speed={0.14}
          size={0.05}
        />
      ))}
    </group>
  )
}

function HoloTable({ title, status, activeCount }: { title: string; status: string; activeCount: number }) {
  const ringA = useRef<THREE.Mesh>(null)
  const ringB = useRef<THREE.Mesh>(null)
  const halo = useRef<THREE.Group>(null)
  const screen = useScreenTexture(title, status, activeCount)

  useFrame((frame) => {
    const time = frame.clock.elapsedTime
    if (ringA.current) ringA.current.rotation.z = time * 0.6
    if (ringB.current) ringB.current.rotation.z = -time * 0.45
    if (halo.current) {
      halo.current.rotation.y = time * 0.3
      halo.current.position.y = 1.85 + Math.sin(time * 1.3) * 0.06
    }
  })

  return (
    <group position={[TABLE[0], 0, TABLE[1]]}>
      <mesh position={[0, 0.32, 0]}>
        <cylinderGeometry args={[1.7, 1.9, 0.36, 40]} />
        <meshStandardMaterial color="#0c1524" metalness={0.5} roughness={0.45} />
      </mesh>
      <mesh position={[0, 0.52, 0]}>
        <cylinderGeometry args={[1.5, 1.55, 0.05, 40]} />
        <meshStandardMaterial color="#22d3ee" metalness={0.3} roughness={0.3} emissive="#083344" emissiveIntensity={0.8} />
      </mesh>

      <mesh ref={ringA} position={[0, 1.55, 0]} rotation={[Math.PI / 2, 0, 0]}>
        <torusGeometry args={[1.25, 0.015, 6, 60]} />
        <meshBasicMaterial color="#22d3ee" transparent opacity={0.55} toneMapped={false} />
      </mesh>
      <mesh ref={ringB} position={[0, 1.8, 0]} rotation={[Math.PI / 2, 0.3, 0]}>
        <torusGeometry args={[0.95, 0.012, 6, 60]} />
        <meshBasicMaterial color="#f43fce" transparent opacity={0.45} toneMapped={false} />
      </mesh>

      <group ref={halo} position={[0, 1.85, 0]}>
        <mesh>
          <icosahedronGeometry args={[0.42, 1]} />
          <meshBasicMaterial color="#22d3ee" wireframe transparent opacity={0.5} toneMapped={false} />
        </mesh>
        <mesh>
          <icosahedronGeometry args={[0.24, 0]} />
          <meshBasicMaterial color="#f43fce" wireframe transparent opacity={0.6} toneMapped={false} />
        </mesh>
      </group>

      <sprite position={[0, 2.85, 0]} scale={[1.9, 1.1, 1]}>
        <spriteMaterial map={screen} transparent depthWrite={false} toneMapped={false} />
      </sprite>

      <mesh position={[0, 1.2, 0]}>
        <cylinderGeometry args={[0.9, 1.3, 1.4, 32, 1, true]} />
        <meshBasicMaterial
          color="#22d3ee"
          transparent
          opacity={0.06}
          side={THREE.DoubleSide}
          blending={THREE.AdditiveBlending}
          depthWrite={false}
          toneMapped={false}
        />
      </mesh>

      <pointLight color="#22d3ee" intensity={14} distance={7} position={[0, 1.6, 0]} />
      <pointLight color="#f43fce" intensity={7} distance={5} position={[0, 0.9, 0.8]} />
    </group>
  )
}

function Window({ position, variant }: { position: [number, number, number]; variant: number }) {
  const texture = useWindowTexture(variant)
  return (
    <group position={position}>
      <mesh>
        <boxGeometry args={[2.8, 1.8, 0.09]} />
        <meshStandardMaterial color="#0a1322" metalness={0.5} roughness={0.4} />
      </mesh>
      <mesh position={[0, 0, 0.06]}>
        <planeGeometry args={[2.6, 1.6]} />
        <meshBasicMaterial map={texture} toneMapped={false} />
      </mesh>
      <mesh position={[0, 0, 0.09]}>
        <boxGeometry args={[0.04, 1.6, 0.02]} />
        <meshBasicMaterial color="#050b16" />
      </mesh>
      <mesh position={[0, 0, 0.09]}>
        <boxGeometry args={[2.6, 0.04, 0.02]} />
        <meshBasicMaterial color="#050b16" />
      </mesh>
      <pointLight color={variant % 2 === 0 ? '#7dd3fc' : '#f0abfc'} intensity={6} distance={5.5} position={[0, 0, 0.8]} />
    </group>
  )
}

function Plant({ position, scale = 1 }: { position: [number, number, number]; scale?: number }) {
  return (
    <group position={position} scale={scale}>
      <mesh position={[0, 0.18, 0]}>
        <cylinderGeometry args={[0.2, 0.26, 0.36, 12]} />
        <meshStandardMaterial color="#131b2c" roughness={0.7} />
      </mesh>
      <mesh position={[0, 0.38, 0]}>
        <cylinderGeometry args={[0.04, 0.05, 0.3, 6]} />
        <meshStandardMaterial color="#1f3a2a" roughness={0.9} />
      </mesh>
      {[
        [0, 0.68, 0, 0.3],
        [0.18, 0.6, 0.08, 0.22],
        [-0.16, 0.58, -0.06, 0.2],
        [0.06, 0.52, -0.16, 0.18],
      ].map(([x, y, z, size], index) => (
        <mesh key={index} position={[x, y, z]} rotation={[index * 0.6, index * 0.9, 0]}>
          <icosahedronGeometry args={[size, 0]} />
          <meshStandardMaterial
            color={index % 2 === 0 ? '#2f7a52' : '#3f9a66'}
            roughness={0.85}
            flatShading
          />
        </mesh>
      ))}
    </group>
  )
}

function CoffeeCorner() {
  return (
    <group position={[-8.4, 0, 6.6]}>
      <mesh position={[0, 0.5, 0]}>
        <boxGeometry args={[1.6, 0.9, 0.8]} />
        <meshStandardMaterial color="#101a2c" metalness={0.3} roughness={0.6} />
      </mesh>
      <mesh position={[0, 0.96, 0]}>
        <boxGeometry args={[1.66, 0.06, 0.86]} />
        <meshStandardMaterial color="#1a2740" metalness={0.5} roughness={0.4} />
      </mesh>
      <mesh position={[-0.4, 1.16, 0]}>
        <boxGeometry args={[0.34, 0.4, 0.28]} />
        <meshStandardMaterial color="#0a1120" metalness={0.6} roughness={0.35} />
      </mesh>
      <mesh position={[-0.4, 1.12, 0.15]}>
        <planeGeometry args={[0.22, 0.14]} />
        <meshBasicMaterial color="#a3e635" toneMapped={false} />
      </mesh>
      {[0.1, 0.34, 0.5].map((x) => (
        <mesh key={x} position={[x, 1.05, 0.12]}>
          <cylinderGeometry args={[0.055, 0.045, 0.11, 10]} />
          <meshStandardMaterial color="#d9c7a7" roughness={0.8} />
        </mesh>
      ))}
      <pointLight color="#a3e635" intensity={5} distance={4} position={[0, 1.4, 0.4]} />
    </group>
  )
}

function Room() {
  return (
    <group>
      <mesh position={[0, -0.16, 0]}>
        <boxGeometry args={[21, 0.3, 17]} />
        <meshStandardMaterial color="#0a1120" metalness={0.3} roughness={0.75} />
      </mesh>
      <Grid
        position={[0, 0.004, 0]}
        args={[20, 16]}
        cellSize={0.8}
        cellThickness={0.5}
        cellColor="#13253f"
        sectionSize={3}
        sectionThickness={0.9}
        sectionColor="#1c3a60"
        fadeDistance={38}
        fadeStrength={1.5}
        infiniteGrid={false}
      />

      <mesh position={[0, 3.2, -8.55]}>
        <boxGeometry args={[21, 6.4, 0.2]} />
        <meshStandardMaterial color="#080e1b" metalness={0.2} roughness={0.85} />
      </mesh>
      <mesh position={[-10.55, 3.2, 0]}>
        <boxGeometry args={[0.2, 6.4, 17]} />
        <meshStandardMaterial color="#080e1b" metalness={0.2} roughness={0.85} />
      </mesh>
      <mesh position={[10.55, 3.2, 0]}>
        <boxGeometry args={[0.2, 6.4, 17]} />
        <meshStandardMaterial color="#080e1b" metalness={0.2} roughness={0.85} />
      </mesh>

      <mesh position={[0, 0.18, -8.42]}>
        <boxGeometry args={[20.6, 0.03, 0.03]} />
        <meshBasicMaterial color="#22d3ee" transparent opacity={0.6} toneMapped={false} />
      </mesh>
      <mesh position={[0, 5.9, -8.42]}>
        <boxGeometry args={[20.6, 0.03, 0.03]} />
        <meshBasicMaterial color="#f43fce" transparent opacity={0.5} toneMapped={false} />
      </mesh>
      <mesh position={[-10.42, 3.2, 0]}>
        <boxGeometry args={[0.03, 6, 0.04]} />
        <meshBasicMaterial color="#8b5cf6" transparent opacity={0.4} toneMapped={false} />
      </mesh>
      <mesh position={[10.42, 3.2, 0]}>
        <boxGeometry args={[0.03, 6, 0.04]} />
        <meshBasicMaterial color="#8b5cf6" transparent opacity={0.4} toneMapped={false} />
      </mesh>

      <Window position={[-7.8, 3.9, -8.38]} variant={1} />
      <Window position={[7.8, 3.9, -8.38]} variant={2} />

      <Plant position={[-9.6, 0, -6.6]} scale={1.15} />
      <Plant position={[9.6, 0, -6.6]} />
      <Plant position={[9.5, 0, 7.4]} scale={0.9} />
      <CoffeeCorner />

      <mesh position={[0, 6.2, -1.5]}>
        <boxGeometry args={[12, 0.08, 0.35]} />
        <meshStandardMaterial color="#0a1526" metalness={0.5} roughness={0.5} />
      </mesh>
      <pointLight color="#22d3ee" intensity={26} distance={18} position={[-5, 5.6, 2]} />
      <pointLight color="#f43fce" intensity={22} distance={17} position={[5, 5.4, -2]} />
      <pointLight color="#8b5cf6" intensity={18} distance={16} position={[0, 5.2, 5]} />
    </group>
  )
}

export function OfficeScene({
  title,
  source,
  status,
  agents,
  selectedAgentId,
  onSelectAgent,
}: OfficeSceneProps) {
  const placed = useMemo(
    () =>
      agents.map((agent, index) => ({
        agent,
        spot: SPOTS[agent.id] ?? FALLBACK_SPOTS[index % FALLBACK_SPOTS.length],
        seed: seedOf(agent.id),
      })),
    [agents],
  )

  const activeCount = agents.filter((agent) => agent.active).length

  return (
    <Canvas
      dpr={[1, 1.7]}
      camera={{ position: [8.6, 7.4, 15.6], fov: 40 }}
      gl={{ antialias: true, alpha: false, powerPreference: 'high-performance' }}
      onPointerMissed={() => onSelectAgent(null)}
    >
      <color attach="background" args={['#05060f']} />
      <fog attach="fog" args={['#05060f', 24, 50]} />

      <ambientLight intensity={0.75} />
      <hemisphereLight args={['#9fc8ff', '#0a0f1e', 0.45]} />
      <directionalLight position={[7, 12, 8]} intensity={1.05} color="#a5f3fc" />
      <directionalLight position={[-8, 5, -4]} intensity={0.55} color="#f0abfc" />

      <Room />
      <WallScreen title={title} source={source} status={status} activeCount={activeCount} />
      <HoloTable title={title} status={status} activeCount={activeCount} />
      <CoreDispatch agents={agents} />

      {placed.map(({ agent, spot, seed }) => (
        <group key={agent.id}>
          <Desk agent={agent} spot={spot} seed={seed} />
          <DataFlow agent={agent} spot={spot} />
          <Person
            agent={agent}
            spot={spot}
            seed={seed}
            selected={selectedAgentId === agent.id}
            onSelect={onSelectAgent}
          />
        </group>
      ))}

      <OrbitControls
        makeDefault
        enablePan={false}
        enableZoom
        minDistance={12}
        maxDistance={30}
        autoRotate={false}
        minPolarAngle={Math.PI / 5}
        maxPolarAngle={Math.PI / 2.1}
        target={[0, 1.0, -0.6]}
      />

      <EffectComposer multisampling={0}>
        <Bloom intensity={0.85} luminanceThreshold={0.22} luminanceSmoothing={0.4} mipmapBlur />
      </EffectComposer>
    </Canvas>
  )
}

function WallScreen({
  title,
  source,
  status,
  activeCount,
}: {
  title: string
  source: string
  status: string
  activeCount: number
}) {
  const texture = useScreenTexture(title, status, activeCount)
  const sourceTexture = useScreenTexture(`fuente · ${source}`, '', 0)
  return (
    <group position={[0, 4.15, -8.4]}>
      <mesh>
        <boxGeometry args={[7.4, 3.1, 0.12]} />
        <meshStandardMaterial color="#060b16" metalness={0.6} roughness={0.35} />
      </mesh>
      <mesh position={[0, 0, 0.075]}>
        <planeGeometry args={[7.0, 2.75]} />
        <meshBasicMaterial map={texture} toneMapped={false} />
      </mesh>
      <mesh position={[0, -1.62, 0.1]}>
        <planeGeometry args={[3.2, 0.28]} />
        <meshBasicMaterial color="#22d3ee" transparent opacity={0.18} toneMapped={false} />
      </mesh>
      <sprite position={[0, -1.95, 0.2]} scale={[2.6, 0.5, 1]}>
        <spriteMaterial
          map={sourceTexture}
          transparent
          opacity={0.55}
          depthWrite={false}
          toneMapped={false}
        />
      </sprite>
      <pointLight color="#22d3ee" intensity={10} distance={9} position={[0, 0, 1.4]} />
    </group>
  )
}
