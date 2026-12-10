import { useEffect, useState, type FormEvent } from 'react'
import { AlertTriangle, Car, Plus, Search } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { errMsg } from '../lib/format'
import { Badge, Button, Card, Checkbox, ErrorBox, Field, Input, Modal, PageHeader, Select, Spinner, useToast } from '../components/ui'

export default function Vehicles() {
  const { can } = useAuth()
  const toast = useToast()
  const [rows, setRows] = useState<any[]>([])
  const [customers, setCustomers] = useState<any[]>([])
  const [q, setQ] = useState('')
  const [loading, setLoading] = useState(true)
  const [open, setOpen] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [form, setForm] = useState({
    customer_id: '', plate: '', brand: '', model: '', year: '2023', color: '',
    fuel_type: 'gasolina', transmission: 'manual', current_mileage: '0',
    brake_alert: false, oil_leak_alert: false, engine_light_alert: false, critical_notes: '',
  })

  const load = async (search = q) => {
    setLoading(true)
    try {
      setRows((await api.get(`/vehicles${search ? `?q=${encodeURIComponent(search)}` : ''}`)) ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load('')
  }, [])

  const openNew = async () => {
    setErr(null)
    setCustomers((await api.get('/customers')) ?? [])
    setOpen(true)
  }

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      await api.post('/vehicles', {
        ...form,
        customer_id: Number(form.customer_id),
        year: Number(form.year),
        current_mileage: Number(form.current_mileage || 0),
      })
      toast.ok('Vehículo registrado')
      setOpen(false)
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Vehículos"
        subtitle="Parque automotor registrado y alertas técnicas críticas"
        icon={<Car className="size-5" />}
        actions={
          <>
            <div className="relative">
              <Search className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-slate-400" />
              <Input value={q} onChange={(e) => { setQ(e.target.value); load(e.target.value) }} placeholder="Buscar placa, marca o cliente…" className="w-64 pl-9" />
            </div>
            {can('admin', 'recepcion', 'mecanico') && (
              <Button icon={<Plus className="size-4" />} onClick={openNew}>Nuevo vehículo</Button>
            )}
          </>
        }
      />

      <Card padded={false}>
        {loading ? <Spinner /> : (
          <div className="overflow-x-auto">
            <table className="table-base">
              <thead>
                <tr>
                  <th>Placa</th>
                  <th>Vehículo</th>
                  <th>Cliente</th>
                  <th>Kilometraje</th>
                  <th>Alertas críticas</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((v) => (
                  <tr key={v.id}>
                    <td>
                      <span className="inline-block rounded-md border-2 border-slate-800 bg-white px-2.5 py-0.5 font-mono text-xs font-black tracking-widest text-slate-900 shadow-2xs">
                        {v.plate}
                      </span>
                    </td>
                    <td>
                      <div className="font-medium text-slate-800">{v.brand} {v.model} ({v.year})</div>
                      <div className="text-xs text-slate-500">{v.fuel_type} · {v.transmission}</div>
                    </td>
                    <td>{v.customer_name}</td>
                    <td className="tabular-nums">{Number(v.current_mileage).toLocaleString()} km</td>
                    <td>
                      <div className="flex flex-wrap gap-1">
                        {(v.alerts ?? []).length === 0 ? <Badge tone="emerald">Sin alertas</Badge> : (v.alerts ?? []).map((a: string) => (
                          <Badge key={a} tone="rose"><AlertTriangle className="size-3" /> {a}</Badge>
                        ))}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="Registrar vehículo">
        <form onSubmit={submit} className="space-y-4">
          <ErrorBox message={err} />
          <Field label="Cliente propietario">
            <Select required value={form.customer_id} onChange={(e) => setForm({ ...form, customer_id: e.target.value })}>
              <option value="">Seleccione…</option>
              {customers.map((c) => <option key={c.id} value={c.id}>{c.full_name} ({c.document_number})</option>)}
            </Select>
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Placa"><Input required value={form.plate} onChange={(e) => setForm({ ...form, plate: e.target.value })} placeholder="PBA-1234" /></Field>
            <Field label="Año"><Input type="number" required value={form.year} onChange={(e) => setForm({ ...form, year: e.target.value })} /></Field>
            <Field label="Marca"><Input required value={form.brand} onChange={(e) => setForm({ ...form, brand: e.target.value })} placeholder="Toyota" /></Field>
            <Field label="Modelo"><Input required value={form.model} onChange={(e) => setForm({ ...form, model: e.target.value })} placeholder="Hilux" /></Field>
            <Field label="Combustible">
              <Select value={form.fuel_type} onChange={(e) => setForm({ ...form, fuel_type: e.target.value })}>
                <option value="gasolina">Gasolina</option><option value="diesel">Diésel</option><option value="hibrido">Híbrido</option><option value="electrico">Eléctrico</option>
              </Select>
            </Field>
            <Field label="Kilometraje"><Input type="number" value={form.current_mileage} onChange={(e) => setForm({ ...form, current_mileage: e.target.value })} /></Field>
          </div>
          <div className="grid grid-cols-3 gap-2">
            <Checkbox label="Frenos" tone="rose" checked={form.brake_alert} onChange={(v) => setForm({ ...form, brake_alert: v })} />
            <Checkbox label="Fuga aceite" tone="rose" checked={form.oil_leak_alert} onChange={(v) => setForm({ ...form, oil_leak_alert: v })} />
            <Checkbox label="Check Engine" tone="rose" checked={form.engine_light_alert} onChange={(v) => setForm({ ...form, engine_light_alert: v })} />
          </div>
          <Field label="Notas críticas"><Input value={form.critical_notes} onChange={(e) => setForm({ ...form, critical_notes: e.target.value })} /></Field>
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpen(false)}>Cancelar</Button>
            <Button type="submit">Guardar</Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
