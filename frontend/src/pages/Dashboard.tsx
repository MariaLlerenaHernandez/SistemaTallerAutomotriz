import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { AlertTriangle, ArrowRight, Boxes, Car, DollarSign, Flag, Gauge, ShieldCheck, Users, Wallet, Wrench } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { ORDER_STATUS_META, ROLE_LABEL, ROLE_MISSION, STAGE_OWNER, money } from '../lib/format'
import { Badge, Button, Card, PageHeader, Spinner, Stat } from '../components/ui'

const PIPELINE_KEYS = [
  'ingresado',
  'en_diagnostico',
  'presupuesto_enviado',
  'aprobado',
  'en_reparacion',
  'control_calidad',
  'listo_entrega',
  'entregado',
]

export default function Dashboard() {
  const { user, can } = useAuth()
  const [data, setData] = useState<any>(null)
  const [orders, setOrders] = useState<any[]>([])
  const [cash, setCash] = useState<any>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const reqs: Promise<any>[] = [api.get('/reports/dashboard'), api.get('/orders?limit=25')]
    if (can('admin', 'recepcion')) reqs.push(api.get('/cash/current').catch(() => null))
    Promise.all(reqs)
      .then(([d, o, c]) => {
        setData(d)
        setOrders(o ?? [])
        setCash(c ?? null)
      })
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <Spinner />

  const t = data?.totals ?? {}
  const countMap: Record<string, number> = {}
  ;(data?.orders_by_status ?? []).forEach((r: any) => {
    countMap[r.status] = Number(r.total ?? 0)
  })

  // Bandeja prioritaria según el perfil activo
  const myOrders = user?.role === 'mecanico'
    ? orders.filter((o) => Number(o.mechanic_id) === user.id && !['entregado', 'cancelado'].includes(o.status))
    : user?.role === 'recepcion'
      ? orders.filter((o) => ['ingresado', 'presupuesto_enviado', 'listo_entrega'].includes(o.status))
      : orders.slice(0, 8)

  const roleAction = () => {
    switch (user?.role) {
      case 'recepcion':
        return (
          <div className="flex flex-wrap gap-2">
            <Link to="/caja"><Button size="sm" variant="secondary" icon={<Wallet className="size-4" />}>{cash?.open ? 'Caja abierta' : 'Abrir caja'}</Button></Link>
            <Link to="/ordenes"><Button size="sm" icon={<Wrench className="size-4" />}>Gestionar órdenes</Button></Link>
          </div>
        )
      case 'mecanico':
        return <Link to="/ordenes"><Button size="sm" icon={<Wrench className="size-4" />}>Ver mis órdenes en bahía</Button></Link>
      case 'bodeguero':
        return <Link to="/inventario"><Button size="sm" icon={<Boxes className="size-4" />}>Ir a Repuestos y Kardex</Button></Link>
      case 'auditor':
        return <Link to="/admin/auditoria"><Button size="sm" icon={<ShieldCheck className="size-4" />}>Revisar Auditoría</Button></Link>
      default:
        return <Link to="/ordenes"><Button size="sm" icon={<Wrench className="size-4" />}>Ver todas las órdenes</Button></Link>
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Telemetría del Taller · v1.2"
        subtitle="Control guiado de bahías, logística por perfil e indicadores operativos"
        icon={<Gauge className="size-5" />}
        actions={<div className="checkered-strip hidden h-7 w-20 rounded-md border border-slate-300 sm:block" />}
      />

      {/* Tarjeta de contexto para que cada perfil entienda su rol al instante */}
      {user && (
        <div className="carbon-bg flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-800 p-5 text-white shadow-md">
          <div className="min-w-0">
            <div className="flex items-center gap-2">
              <span className="rounded-full bg-brand-600 px-2.5 py-0.5 text-[11px] font-bold uppercase tracking-wider">
                {ROLE_LABEL[user.role]}
              </span>
              <span className="text-xs text-slate-400">Tu puesto hoy · {user.full_name}</span>
            </div>
            <p className="mt-2 text-sm text-slate-200">{ROLE_MISSION[user.role]}</p>
          </div>
          {roleAction()}
        </div>
      )}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Stat label="Órdenes en pista" value={t.active_orders ?? 0} icon={<Wrench className="size-5" />} tone="brand" />
        <Stat label="Vehículos registrados" value={t.vehicles ?? 0} icon={<Car className="size-5" />} tone="slate" />
        <Stat label="Clientes activos" value={t.customers ?? 0} icon={<Users className="size-5" />} tone="amber" />
        <Stat label="Facturación del mes" value={money(t.month_revenue)} icon={<DollarSign className="size-5" />} tone="emerald" />
      </div>

      {/* Pista visual del flujo con responsable por etapa */}
      <Card title="Pista de Flujo de Trabajo" subtitle="Cada etapa muestra quién actúa y cuántas órdenes tiene ahora">
        <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4 lg:grid-cols-8">
          {PIPELINE_KEYS.map((key, idx) => {
            const meta = ORDER_STATUS_META[key] ?? { label: key, tone: 'slate' }
            const owner = STAGE_OWNER[key]?.owner ?? ''
            const cnt = countMap[key] ?? 0
            return (
              <Link
                key={key}
                to={`/ordenes?status=${key}`}
                className="pit-card group flex flex-col justify-between p-3 text-left"
              >
                <div className="flex items-center justify-between">
                  <span className="font-mono text-[10px] font-bold text-slate-400">0{idx + 1}</span>
                  {key === 'entregado' ? (
                    <Flag className="size-3.5 text-emerald-600" />
                  ) : (
                    <span className={`size-2 rounded-full ${cnt > 0 ? 'bg-brand-600' : 'bg-slate-200'}`} />
                  )}
                </div>
                <p className="mt-2 text-2xl font-black tracking-tight text-slate-900 tabular-nums group-hover:text-brand-600">
                  {cnt}
                </p>
                <p className="mt-0.5 text-[11px] font-bold text-slate-800">{meta.label}</p>
                <p className="mt-0.5 text-[10px] font-medium text-slate-400">{owner}</p>
              </Link>
            )
          })}
        </div>
      </Card>

      <div className="grid gap-6 lg:grid-cols-3">
        <Card
          title={
            user?.role === 'mecanico'
              ? 'Tus órdenes pendientes en bahía'
              : user?.role === 'recepcion'
                ? 'Pendientes de recepción / cobro'
                : 'Órdenes recientes en bahía'
          }
          className="lg:col-span-2"
          padded={false}
        >
          <div className="overflow-x-auto">
            <table className="table-base">
              <thead>
                <tr>
                  <th>Orden</th>
                  <th>Vehículo</th>
                  <th>Turno actual</th>
                  <th>Estado</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                {myOrders.length === 0 ? (
                  <tr><td colSpan={5} className="text-center text-slate-500">No tienes órdenes pendientes en esta bandeja.</td></tr>
                ) : myOrders.slice(0, 8).map((o) => {
                  const st = ORDER_STATUS_META[o.status] ?? { label: o.status, tone: 'slate' }
                  const owner = STAGE_OWNER[o.status]?.owner ?? '—'
                  return (
                    <tr key={o.id}>
                      <td className="font-mono font-bold text-brand-600">
                        <Link to={`/ordenes/${o.id}`} className="hover:underline">{o.order_number}</Link>
                      </td>
                      <td>
                        <span className="inline-block rounded border border-slate-300 bg-slate-50 px-1.5 py-0.5 font-mono text-xs font-bold text-slate-900">
                          {o.plate}
                        </span>
                        <div className="mt-0.5 text-xs text-slate-500">{o.brand} {o.model} · {o.customer_name}</div>
                      </td>
                      <td className="text-xs font-semibold text-slate-600">{owner}</td>
                      <td><Badge tone={st.tone}>{st.label}</Badge></td>
                      <td className="text-right">
                        <Link to={`/ordenes/${o.id}`} className="inline-flex items-center gap-1 text-xs font-bold text-brand-600 hover:underline">
                          Abrir <ArrowRight className="size-3.5" />
                        </Link>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </Card>

        <Card title="Alertas de stock bajo">
          {(data?.low_stock_parts ?? []).length === 0 ? (
            <p className="text-sm text-slate-500">Todos los repuestos están sobre el stock mínimo.</p>
          ) : (
            <div className="space-y-2.5">
              {data.low_stock_parts.map((p: any) => (
                <div key={p.id} className="pit-card flex items-center justify-between border-amber-200 bg-amber-50/70 px-3 py-2.5 text-xs text-amber-950">
                  <span className="flex items-center gap-1.5 font-semibold">
                    <AlertTriangle className="size-3.5 text-amber-600" /> {p.name}
                  </span>
                  <span className="font-mono font-bold">{p.current_stock} / min {p.min_stock}</span>
                </div>
              ))}
            </div>
          )}
        </Card>
      </div>
    </div>
  )
}
