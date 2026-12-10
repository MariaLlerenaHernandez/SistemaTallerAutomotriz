import { useState, type FormEvent } from 'react'
import { Eye, EyeOff, Flag, Gauge, KeyRound, Lock, Mail, Power, ShieldCheck, Wrench } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth, type User } from '../lib/auth'
import { errMsg } from '../lib/format'
import { ErrorBox, Notice } from '../components/ui'

const DEMO_ROLES = [
  {
    code: 'P1',
    short: 'ADMIN',
    role: 'Administrador',
    email: 'admin@sigotaller.com',
    desc: 'Control total, usuarios y catálogos',
    accent: '#dc2626',
  },
  {
    code: 'P2',
    short: 'CAJA',
    role: 'Asesor / Caja',
    email: 'recepcion@sigotaller.com',
    desc: 'Ingreso, presupuestos OTP y caja ciega',
    accent: '#f59e0b',
  },
  {
    code: 'P3',
    short: 'MEC',
    role: 'Mecánico',
    email: 'mecanico.torres@sigotaller.com',
    desc: 'Diagnóstico, reparación y notas SHA-256',
    accent: '#10b981',
  },
  {
    code: 'P4',
    short: 'BOD',
    role: 'Bodega',
    email: 'bodega@sigotaller.com',
    desc: 'Repuestos, traslados y Kardex',
    accent: '#38bdf8',
  },
  {
    code: 'P5',
    short: 'AUD',
    role: 'Auditor',
    email: 'auditor@sigotaller.com',
    desc: 'Reportes, comisiones y log inmutable',
    accent: '#a855f7',
  },
]

const SPOKE_ANGLES = [0, 72, 144, 216, 288]

function wedgePath(cx: number, cy: number, rIn: number, rOut: number, startDeg: number, endDeg: number) {
  const rad = (d: number) => ((d - 90) * Math.PI) / 180
  const x1 = cx + rOut * Math.cos(rad(startDeg))
  const y1 = cy + rOut * Math.sin(rad(startDeg))
  const x2 = cx + rOut * Math.cos(rad(endDeg))
  const y2 = cy + rOut * Math.sin(rad(endDeg))
  const x3 = cx + rIn * Math.cos(rad(endDeg))
  const y3 = cy + rIn * Math.sin(rad(endDeg))
  const x4 = cx + rIn * Math.cos(rad(startDeg))
  const y4 = cy + rIn * Math.sin(rad(startDeg))
  return `M ${x1} ${y1} A ${rOut} ${rOut} 0 0 1 ${x2} ${y2} L ${x3} ${y3} A ${rIn} ${rIn} 0 0 0 ${x4} ${y4} Z`
}

function InteractiveWheel({
  activeIdx,
  selectedIdx,
  onHover,
  onSelect,
}: {
  activeIdx: number | null
  selectedIdx: number | null
  onHover: (idx: number | null) => void
  onSelect: (idx: number) => void
}) {
  const displayIdx = activeIdx ?? selectedIdx
  const activeTag = displayIdx !== null ? DEMO_ROLES[displayIdx] : null

  return (
    <div className="relative flex flex-col items-center">
      <div className="animate-wheel relative size-64 sm:size-72 select-none">
        <svg viewBox="0 0 260 260" className="size-full overflow-visible drop-shadow-[0_24px_38px_rgba(0,0,0,0.65)]">
          <defs>
            <radialGradient id="tireGrad" cx="50%" cy="50%" r="50%">
              <stop offset="68%" stopColor="#181b22" />
              <stop offset="88%" stopColor="#0b0d11" />
              <stop offset="100%" stopColor="#262b36" />
            </radialGradient>
            <radialGradient id="rotorGrad" cx="50%" cy="50%" r="50%">
              <stop offset="0%" stopColor="#374151" />
              <stop offset="70%" stopColor="#9ca3af" />
              <stop offset="100%" stopColor="#6b7280" />
            </radialGradient>
          </defs>

          <circle cx="130" cy="130" r="118" fill="url(#tireGrad)" stroke="#2b303c" strokeWidth="3" />
          {Array.from({ length: 24 }).map((_, i) => {
            const ang = (i * 15 * Math.PI) / 180
            const x1 = 130 + 109 * Math.cos(ang)
            const y1 = 130 + 109 * Math.sin(ang)
            const x2 = 130 + 117 * Math.cos(ang)
            const y2 = 130 + 117 * Math.sin(ang)
            return <line key={i} x1={x1} y1={y1} x2={x2} y2={y2} stroke="#2f3542" strokeWidth="3" strokeLinecap="round" />
          })}

          <circle cx="130" cy="130" r="95" fill="none" stroke="#dc2626" strokeWidth="2.5" strokeDasharray="36 10" opacity="0.88" />
          <circle cx="130" cy="130" r="88" fill="#12151c" stroke="#4b5563" strokeWidth="2" />
          <circle cx="130" cy="130" r="76" fill="url(#rotorGrad)" opacity="0.22" />
          <path d="M 192 78 A 82 82 0 0 1 206 146 L 188 142 A 64 64 0 0 0 177 92 Z" fill="#dc2626" stroke="#7f1d1d" strokeWidth="1.5" />

          {SPOKE_ANGLES.map((angle, idx) => {
            const isOut = activeIdx === idx
            const isPicked = selectedIdx === idx && activeIdx === null
            const midDeg = angle + 36
            const rad = ((midDeg - 90) * Math.PI) / 180
            const dist = isOut ? 19 : isPicked ? 9 : 0
            const dx = Math.cos(rad) * dist
            const dy = Math.sin(rad) * dist
            const tag = DEMO_ROLES[idx]

            return (
              <g
                key={idx}
                className="wheel-spoke cursor-pointer"
                style={{
                  transform: `translate(${dx}px, ${dy}px) rotate(${isOut ? 4 : 0}deg)`,
                  filter: isOut || isPicked ? `drop-shadow(0 0 14px ${tag.accent})` : 'none',
                }}
                onPointerEnter={() => onHover(idx)}
                onPointerLeave={() => onHover(null)}
                onClick={() => onSelect(idx)}
              >
                <path
                  d={wedgePath(130, 130, 38, 86, angle + 4, angle + 68)}
                  fill={isOut || isPicked ? tag.accent : '#1f242f'}
                  fillOpacity={isOut ? 0.95 : 0.88}
                  stroke={isOut || isPicked ? '#ffffff' : '#4b5563'}
                  strokeWidth={isOut ? 2.2 : 1.2}
                />
                <path
                  d={wedgePath(130, 130, 44, 78, angle + 28, angle + 44)}
                  fill={isOut || isPicked ? '#ffffff' : '#94a3b8'}
                  fillOpacity={isOut ? 0.9 : 0.35}
                />
                <text
                  x={130 + 62 * Math.cos(rad)}
                  y={130 + 62 * Math.sin(rad)}
                  textAnchor="middle"
                  dominantBaseline="central"
                  fill={isOut || isPicked ? '#ffffff' : '#cbd5e1'}
                  fontSize="11"
                  fontWeight="800"
                  letterSpacing="0.06em"
                >
                  {tag.code}
                </text>
              </g>
            )
          })}

          <circle cx="130" cy="130" r="36" fill="#0f1218" stroke={activeTag ? activeTag.accent : '#dc2626'} strokeWidth="3" />
          <circle cx="130" cy="130" r="28" fill="#181c24" stroke="#334155" strokeWidth="1" />
          {SPOKE_ANGLES.map((a, i) => {
            const r = ((a - 90) * Math.PI) / 180
            return <circle key={i} cx={130 + 21 * Math.cos(r)} cy={130 + 21 * Math.sin(r)} r="2.5" fill="#94a3b8" />
          })}
          <text x="130" y="126" textAnchor="middle" fill="#ffffff" fontSize="11" fontWeight="900" letterSpacing="0.08em">
            {activeTag ? activeTag.short : 'SIGO'}
          </text>
          <text x="130" y="141" textAnchor="middle" fill={activeTag ? activeTag.accent : '#f87171'} fontSize="8" fontWeight="700">
            {activeTag ? activeTag.code : 'TALLER'}
          </text>
        </svg>
      </div>

      <div className="mt-3 flex min-h-9 items-center justify-center">
        {activeTag ? (
          <div className="animate-in inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-4 py-1.5 text-xs font-medium text-white backdrop-blur-xs">
            <span className="size-2.5 rounded-full" style={{ backgroundColor: activeTag.accent }} />
            <strong>{activeTag.role}:</strong>
            <span className="text-slate-200">{activeTag.desc}</span>
          </div>
        ) : (
          <p className="text-xs text-slate-400">Pasa el cursor por una marcha (P1–P5) o sobre la llanta</p>
        )}
      </div>
    </div>
  )
}

export default function Login() {
  const { login, logoutReason } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPw, setShowPw] = useState(false)
  const [mfaToken, setMfaToken] = useState<string | null>(null)
  const [code, setCode] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [activeIdx, setActiveIdx] = useState<number | null>(null)
  const [selectedIdx, setSelectedIdx] = useState<number | null>(null)

  const selectDemo = (idx: number) => {
    const t = DEMO_ROLES[idx]
    setSelectedIdx(idx)
    setEmail(t.email)
    setPassword('Taller2026!')
    setError(null)
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setLoading(true)
    try {
      if (mfaToken) {
        const res = await api.post<{ token: string; user: User }>('/auth/mfa/verify', { mfa_token: mfaToken, code })
        login(res.token, res.user)
      } else {
        const res = await api.post<{ token?: string; user?: User; mfa_required?: boolean; mfa_token?: string }>('/auth/login', { email, password })
        if (res.mfa_required && res.mfa_token) {
          setMfaToken(res.mfa_token)
        } else if (res.token && res.user) {
          login(res.token, res.user)
        }
      }
    } catch (err) {
      setError(errMsg(err))
    } finally {
      setLoading(false)
    }
  }

  const currentRole = (activeIdx ?? selectedIdx) !== null ? DEMO_ROLES[(activeIdx ?? selectedIdx)!] : null

  return (
    <div className="carbon-bg min-h-screen text-white lg:grid lg:grid-cols-[1.12fr_auto_0.92fr]">
      {/* Columna izquierda: Hero Pit-Stop + Llanta interactiva + Selector de Marchas P1-P5 */}
      <div className="flex flex-col justify-between p-6 sm:p-10 lg:p-12">
        <div>
          <div className="flex flex-wrap items-center gap-3">
            <div className="grid size-10 place-items-center rounded-xl bg-brand-600 text-white shadow-md ring-1 ring-brand-400/50">
              <Wrench className="size-5" />
            </div>
            <div>
              <p className="text-lg font-black tracking-tight text-white">SIGO-TALLER</p>
              <p className="font-mono text-[11px] font-semibold tracking-widest text-brand-400 uppercase">Pit-Stop Operations</p>
            </div>
            <span className="ml-auto inline-flex items-center gap-1.5 rounded-full border border-brand-500/40 bg-brand-500/15 px-3 py-1 text-xs font-bold tracking-wider text-brand-300 uppercase">
              <Flag className="size-3.5" /> Racing Workshop
            </span>
          </div>

          <h1 className="mt-7 max-w-xl text-4xl leading-[1.06] font-black tracking-tight text-white sm:text-5xl">
            Ingresa, <span className="text-brand-500">diagnostica</span> y entrega.
          </h1>
          <p className="mt-3 max-w-lg text-sm leading-relaxed text-slate-300">
            Control de bahías sin choques, órdenes de servicio en 9 estados, notas técnicas firmadas con SHA-256,
            aprobación OTP y Kardex transaccional.
          </p>
        </div>

        {/* Llanta interactiva protagonista */}
        <div className="my-6">
          <InteractiveWheel activeIdx={activeIdx} selectedIdx={selectedIdx} onHover={setActiveIdx} onSelect={selectDemo} />
        </div>

        {/* Selector de Marchas P1 - P5 */}
        <div>
          <div className="mb-2 flex items-center justify-between">
            <span className="font-mono text-xs font-bold tracking-wider text-slate-400 uppercase">
              Selector de Marchas · Cuentas Demo
            </span>
            <span className="font-mono text-xs text-slate-400">Clave: <strong className="text-white">Taller2026!</strong></span>
          </div>

          <div className="grid grid-cols-2 gap-2.5 rounded-2xl border border-white/10 bg-black/45 p-2.5 sm:grid-cols-5">
            {DEMO_ROLES.map((r, idx) => {
              const isSelected = selectedIdx === idx
              return (
                <button
                  key={r.email}
                  type="button"
                  onPointerEnter={() => setActiveIdx(idx)}
                  onPointerLeave={() => setActiveIdx(null)}
                  onFocus={() => setActiveIdx(idx)}
                  onBlur={() => setActiveIdx(null)}
                  onClick={() => selectDemo(idx)}
                  className={`gear-btn relative flex flex-col justify-between rounded-xl border p-3 text-left ${
                    isSelected
                      ? 'border-brand-500 bg-brand-600/20 shadow-[0_0_18px_rgba(220,38,38,0.28)]'
                      : 'border-white/10 bg-white/[0.04] hover:border-white/30 hover:bg-white/[0.09]'
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="font-mono text-xs font-black" style={{ color: r.accent }}>{r.code}</span>
                    <span
                      className="size-2 rounded-full"
                      style={{ backgroundColor: isSelected ? r.accent : 'rgba(255,255,255,0.2)' }}
                    />
                  </div>
                  <div className="mt-2">
                    <p className="text-xs font-extrabold text-white">{r.short}</p>
                    <p className="truncate text-[11px] text-slate-400">{r.role}</p>
                  </div>
                </button>
              )
            })}
          </div>
        </div>
      </div>

      {/* Separador vertical bandera a cuadros */}
      <div className="checkered-strip hidden w-3.5 opacity-85 lg:block" />

      {/* Columna derecha: Consola oscura Cockpit de Arranque */}
      <div className="flex items-center justify-center bg-[#090b0f]/90 p-6 sm:p-10">
        <div className="cockpit-bezel relative w-full max-w-md rounded-2xl border border-white/15 p-6 sm:p-7">
          {/* Tornillos decorativos de panel automotriz */}
          <span className="absolute top-3 left-3 size-1.5 rounded-full bg-slate-600" />
          <span className="absolute top-3 right-3 size-1.5 rounded-full bg-slate-600" />
          <span className="absolute bottom-3 left-3 size-1.5 rounded-full bg-slate-600" />
          <span className="absolute bottom-3 right-3 size-1.5 rounded-full bg-slate-600" />

          {/* Barra superior ECU / Estado */}
          <div className="flex items-center justify-between border-b border-white/10 pb-4">
            <div>
              <p className="font-mono text-xs font-bold tracking-widest text-brand-400 uppercase">ECU · ACCESS CONTROL</p>
              <h2 className="mt-0.5 text-xl font-black tracking-tight text-white">
                {mfaToken ? 'Verificación MFA' : 'Consola de Arranque'}
              </h2>
            </div>
            <span className="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 font-mono text-[11px] font-bold text-emerald-400">
              <span className="size-2 animate-pulse rounded-full bg-emerald-400" /> ONLINE
            </span>
          </div>

          {/* Mini barra de telemetría dinámica */}
          <div className="mt-4 grid grid-cols-3 gap-2 rounded-xl border border-white/10 bg-black/50 p-2.5 font-mono text-[11px]">
            <div>
              <span className="text-slate-500">PERFIL</span>
              <p className="truncate font-bold" style={{ color: currentRole ? currentRole.accent : '#e2e8f0' }}>
                {currentRole ? `${currentRole.code} · ${currentRole.short}` : 'MANUAL'}
              </p>
            </div>
            <div>
              <span className="text-slate-500">SISTEMA</span>
              <p className="font-bold text-white">GO + PG16</p>
            </div>
            <div>
              <span className="text-slate-500">SEGURIDAD</span>
              <p className="font-bold text-emerald-400">JWT · RBAC</p>
            </div>
          </div>

          <form onSubmit={submit} className="mt-5 space-y-4">
            {logoutReason && !error && <Notice tone="amber">{logoutReason}</Notice>}
            <ErrorBox message={error} />

            {mfaToken ? (
              <div>
                <label className="mb-1.5 block font-mono text-xs font-bold tracking-wider text-slate-400 uppercase">
                  Código TOTP (6 dígitos)
                </label>
                <div className="cockpit-field flex items-center rounded-xl border border-slate-700/80 bg-[#080a0e] px-3">
                  <KeyRound className="size-4 shrink-0 text-brand-400" />
                  <input
                    autoFocus
                    inputMode="numeric"
                    maxLength={6}
                    value={code}
                    onChange={(e) => setCode(e.target.value.replace(/\D/g, ''))}
                    className="w-full bg-transparent px-3 py-3 text-center font-mono text-xl font-bold tracking-[0.45em] text-white placeholder:text-slate-600 focus:outline-none"
                    placeholder="000000"
                  />
                </div>
              </div>
            ) : (
              <>
                <div>
                  <label className="mb-1.5 block font-mono text-xs font-bold tracking-wider text-slate-400 uppercase">
                    Correo institucional
                  </label>
                  <div className="cockpit-field flex items-center gap-2.5 rounded-xl border border-slate-700/80 bg-[#080a0e] px-3">
                    <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-white/5 text-brand-400">
                      <Mail className="size-4" />
                    </span>
                    <input
                      type="email"
                      required
                      autoComplete="username"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      className="w-full bg-transparent py-3 text-sm font-medium text-white placeholder:text-slate-500 focus:outline-none"
                      placeholder="usuario@sigotaller.com"
                    />
                  </div>
                </div>

                <div>
                  <label className="mb-1.5 block font-mono text-xs font-bold tracking-wider text-slate-400 uppercase">
                    Contraseña
                  </label>
                  <div className="cockpit-field flex items-center gap-2.5 rounded-xl border border-slate-700/80 bg-[#080a0e] px-3">
                    <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-white/5 text-brand-400">
                      <Lock className="size-4" />
                    </span>
                    <input
                      type={showPw ? 'text' : 'password'}
                      required
                      autoComplete="current-password"
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      className="w-full bg-transparent py-3 text-sm font-medium text-white placeholder:text-slate-500 focus:outline-none"
                      placeholder="••••••••"
                    />
                    <button
                      type="button"
                      onClick={() => setShowPw((v) => !v)}
                      className="rounded-lg p-1.5 text-slate-400 transition hover:bg-white/10 hover:text-white"
                      title={showPw ? 'Ocultar' : 'Mostrar'}
                    >
                      {showPw ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
                    </button>
                  </div>
                </div>
              </>
            )}

            {/* Botón circular metálico ENGINE START */}
            <div className="flex flex-col items-center pt-3">
              <div className="rounded-full bg-gradient-to-b from-slate-300 via-slate-500 to-slate-700 p-1.5 shadow-xl">
                <button
                  type="submit"
                  disabled={loading}
                  className="engine-start-btn flex size-24 flex-col items-center justify-center rounded-full border-2 border-white/30 text-white disabled:opacity-60"
                >
                  <Power className="mb-0.5 size-5" />
                  <span className="text-[10px] font-black tracking-widest uppercase">
                    {loading ? 'INIT...' : mfaToken ? 'VERIFY' : 'ENGINE'}
                  </span>
                  <span className="text-xs font-black tracking-widest uppercase">
                    {loading ? 'WAIT' : mfaToken ? 'MFA' : 'START'}
                  </span>
                </button>
              </div>
              <p className="mt-2.5 font-mono text-[11px] tracking-wider text-slate-400 uppercase">
                {mfaToken ? 'Validar código de seguridad' : 'Presiona para arrancar sesión'}
              </p>
            </div>

            {mfaToken && (
              <button
                type="button"
                className="w-full text-center text-xs font-medium text-slate-400 hover:text-white"
                onClick={() => (setMfaToken(null), setCode(''))}
              >
                ← Volver al acceso principal
              </button>
            )}
          </form>

          <div className="mt-5 flex items-center justify-between border-t border-white/10 pt-3 text-[11px] text-slate-400">
            <span className="inline-flex items-center gap-1"><Gauge className="size-3.5 text-brand-400" /> 9 Estados</span>
            <span className="inline-flex items-center gap-1"><ShieldCheck className="size-3.5 text-emerald-400" /> Auditoría Inmutable</span>
          </div>
        </div>
      </div>
    </div>
  )
}
