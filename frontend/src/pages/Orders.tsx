import { useEffect, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { ArrowRight, LayoutGrid, List, Plus, Wrench } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { ORDER_STATUS_META, PRIORITY_TONE, dateTime, errMsg } from '../lib/format'
import { Badge, Button, Card, ErrorBox, Field, Input, Modal, PageHeader, Select, Spinner, Textarea, useToast } from '../components/ui'

export default function Orders() {
  const { can } = useAuth()
  const toast = useToast()
  const [searchParams, setSearchParams] = useSearchParams()
  const [orders, setOrders] = useState<any[]>([])
  const [statusFilter, setStatusFilter] = useState(searchParams.get('status') ?? '')
  const [view, setView] = useState<'cards' | 'table'>('cards')
  const [loading, setLoading] = useState(true)
  const [open, setOpen] = useState(false)

  const [vehicles, setVehicles] = useState<any[]>([])
  const [staff, setStaff] = useState<any[]>([])
  const [bays, setBays] = useState<any[]>([])
  const [form, setForm] = useState({
    vehicle_id: '',
    mechanic_id: '',
    bay_id: '',
    priority: 'normal',
    entry_mileage: '',
    fuel_level: '1/2',
    entry_reason: '',
    hours: '2',
  })
  const [err, setErr] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const load = async (st = statusFilter) => {
    setLoading(true)
    try {
      const q = st ? `?status=${encodeURIComponent(st)}` : ''
      setOrders((await api.get(`/orders${q}`)) ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load(statusFilter)
  }, [statusFilter])

  const changeFilter = (val: string) => {
    setStatusFilter(val)
    if (val) setSearchParams({ status: val })
    else setSearchParams({})
  }

  const openModal = async () => {
    setErr(null)
    const [v, s, b] = await Promise.all([api.get('/vehicles'), api.get('/staff'), api.get('/catalog/bays')])
    setVehicles(v ?? [])
    setStaff((s ?? []).filter((u: any) => u.role === 'mecanico'))
    setBays(b ?? [])
    setOpen(true)
  }

  const createOrder = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    setSaving(true)
    try {
      const start = new Date()
      const end = new Date(start.getTime() + Number(form.hours || 2) * 3600_000)
      await api.post('/orders', {
        vehicle_id: Number(form.vehicle_id),
        mechanic_id: Number(form.mechanic_id),
        bay_id: Number(form.bay_id),
        priority: form.priority,
        entry_mileage: Number(form.entry_mileage || 0),
        fuel_level: form.fuel_level,
        entry_reason: form.entry_reason,
        scheduled_start: start.toISOString(),
        scheduled_end: end.toISOString(),
      })
      toast.ok('Orden de servicio creada')
      setOpen(false)
      setForm({ vehicle_id: '', mechanic_id: '', bay_id: '', priority: 'normal', entry_mileage: '', fuel_level: '1/2', entry_reason: '', hours: '2' })
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Órdenes de servicio técnico"
        subtitle="Recepción, asignación de bahías y flujo de trabajo por estado"
        icon={<Wrench className="size-5" />}
        actions={
          <>
            <div className="inline-flex rounded-lg border border-slate-300 bg-white p-0.5">
              <button
                type="button"
                onClick={() => setView('cards')}
                className={`rounded-md p-1.5 transition-colors ${view === 'cards' ? 'bg-carbon-900 text-white' : 'text-slate-500 hover:text-slate-800'}`}
                title="Vista tarjetas"
              >
                <LayoutGrid className="size-4" />
              </button>
              <button
                type="button"
                onClick={() => setView('table')}
                className={`rounded-md p-1.5 transition-colors ${view === 'table' ? 'bg-carbon-900 text-white' : 'text-slate-500 hover:text-slate-800'}`}
                title="Vista tabla"
              >
                <List className="size-4" />
              </button>
            </div>
            <Select value={statusFilter} onChange={(e) => changeFilter(e.target.value)} className="w-48">
              <option value="">Todos los estados</option>
              {Object.entries(ORDER_STATUS_META).map(([k, v]) => (
                <option key={k} value={k}>{v.label}</option>
              ))}
            </Select>
            {can('admin', 'recepcion', 'mecanico') && (
              <Button icon={<Plus className="size-4" />} onClick={openModal}>Nueva orden</Button>
            )}
          </>
        }
      />

      {loading ? (
        <Spinner />
      ) : view === 'cards' ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {orders.map((o) => {
            const st = ORDER_STATUS_META[o.status] ?? { label: o.status, tone: 'slate' }
            return (
              <Link key={o.id} to={`/ordenes/${o.id}`} className="pit-card group flex flex-col justify-between overflow-hidden">
                <div className="h-1.5 w-full bg-carbon-900 transition-colors group-hover:bg-brand-600" />
                <div className="p-4">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono text-sm font-black text-brand-600">{o.order_number}</span>
                    <div className="flex items-center gap-1.5">
                      <Badge tone={PRIORITY_TONE[o.priority] ?? 'slate'}>{o.priority}</Badge>
                      <Badge tone={st.tone}>{st.label}</Badge>
                    </div>
                  </div>

                  <div className="mt-3 flex items-center gap-2.5">
                    <span className="rounded border-2 border-slate-800 bg-white px-2 py-0.5 font-mono text-xs font-black tracking-wider text-slate-900">
                      {o.plate}
                    </span>
                    <div className="min-w-0">
                      <p className="truncate text-sm font-bold text-slate-900">{o.brand} {o.model}</p>
                      <p className="truncate text-xs text-slate-500">{o.customer_name}</p>
                    </div>
                  </div>

                  <p className="mt-3 line-clamp-2 text-xs text-slate-600">{o.entry_reason}</p>

                  <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3 text-xs text-slate-500">
                    <span>{o.bay_name} · {o.mechanic_name}</span>
                    <span className="inline-flex items-center gap-1 font-semibold text-brand-600 transition-transform group-hover:translate-x-1">
                      Abrir <ArrowRight className="size-3.5" />
                    </span>
                  </div>
                </div>
              </Link>
            )
          })}
        </div>
      ) : (
        <Card padded={false}>
          <div className="overflow-x-auto">
            <table className="table-base">
              <thead>
                <tr>
                  <th>Orden</th>
                  <th>Vehículo / Cliente</th>
                  <th>Bahía</th>
                  <th>Mecánico</th>
                  <th>Prioridad</th>
                  <th>Estado</th>
                  <th>Ingreso</th>
                </tr>
              </thead>
              <tbody>
                {orders.map((o) => {
                  const st = ORDER_STATUS_META[o.status] ?? { label: o.status, tone: 'slate' }
                  return (
                    <tr key={o.id}>
                      <td className="font-mono font-bold text-brand-600">
                        <Link to={`/ordenes/${o.id}`} className="hover:underline">{o.order_number}</Link>
                      </td>
                      <td>
                        <div className="font-medium text-slate-900">{o.plate} · {o.brand} {o.model}</div>
                        <div className="text-xs text-slate-500">{o.customer_name}</div>
                      </td>
                      <td>
                        <div className="text-slate-800">{o.bay_name}</div>
                        <div className="text-xs text-slate-500">{o.branch_name}</div>
                      </td>
                      <td>{o.mechanic_name}</td>
                      <td><Badge tone={PRIORITY_TONE[o.priority] ?? 'slate'}>{o.priority}</Badge></td>
                      <td><Badge tone={st.tone}>{st.label}</Badge></td>
                      <td className="text-xs text-slate-500">{dateTime(o.scheduled_start)}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </Card>
      )}

      <Modal open={open} onClose={() => setOpen(false)} title="Nueva orden de servicio">
        <form onSubmit={createOrder} className="space-y-4">
          <ErrorBox message={err} />
          <Field label="Vehículo">
            <Select required value={form.vehicle_id} onChange={(e) => setForm({ ...form, vehicle_id: e.target.value })}>
              <option value="">Seleccione vehículo…</option>
              {vehicles.map((v) => (
                <option key={v.id} value={v.id}>{v.plate} — {v.brand} {v.model} ({v.customer_name})</option>
              ))}
            </Select>
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Mecánico asignado">
              <Select required value={form.mechanic_id} onChange={(e) => setForm({ ...form, mechanic_id: e.target.value })}>
                <option value="">Seleccione…</option>
                {staff.map((u) => (
                  <option key={u.id} value={u.id}>{u.full_name}</option>
                ))}
              </Select>
            </Field>
            <Field label="Bahía física (RN-03)">
              <Select required value={form.bay_id} onChange={(e) => setForm({ ...form, bay_id: e.target.value })}>
                <option value="">Seleccione…</option>
                {bays.map((b) => (
                  <option key={b.id} value={b.id}>{b.name} ({b.branch_name})</option>
                ))}
              </Select>
            </Field>
          </div>
          <div className="grid grid-cols-3 gap-3">
            <Field label="Prioridad">
              <Select value={form.priority} onChange={(e) => setForm({ ...form, priority: e.target.value })}>
                <option value="normal">Normal</option>
                <option value="urgente">Urgente</option>
                <option value="garantia">Garantía</option>
              </Select>
            </Field>
            <Field label="Kilometraje">
              <Input type="number" value={form.entry_mileage} onChange={(e) => setForm({ ...form, entry_mileage: e.target.value })} placeholder="Ej. 45000" />
            </Field>
            <Field label="Duración est. (h)">
              <Input type="number" min={1} max={24} value={form.hours} onChange={(e) => setForm({ ...form, hours: e.target.value })} />
            </Field>
          </div>
          <Field label="Motivo de ingreso / Falla reportada">
            <Textarea required value={form.entry_reason} onChange={(e) => setForm({ ...form, entry_reason: e.target.value })} placeholder="Describa el síntoma o mantenimiento solicitado" />
          </Field>
          <div className="flex justify-end gap-2 pt-2">
            <Button variant="secondary" onClick={() => setOpen(false)}>Cancelar</Button>
            <Button type="submit" loading={saving}>Registrar ingreso</Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
