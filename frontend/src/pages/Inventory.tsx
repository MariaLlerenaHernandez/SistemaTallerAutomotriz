import { useEffect, useState, type FormEvent } from 'react'
import { ArrowLeftRight, Boxes, Plus } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { dateTime, errMsg, money } from '../lib/format'
import { Badge, Button, Card, ErrorBox, Field, Input, Modal, PageHeader, Select, Spinner, useToast } from '../components/ui'

export default function Inventory() {
  const { can } = useAuth()
  const toast = useToast()
  const [parts, setParts] = useState<any[]>([])
  const [movements, setMovements] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [openMov, setOpenMov] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [mov, setMov] = useState({ part_id: '', branch_id: '1', to_branch_id: '2', movement_type: 'entrada', qty: '1', notes: '' })

  const load = async () => {
    setLoading(true)
    try {
      const [p, m] = await Promise.all([api.get('/parts?branch_id=1'), api.get('/stock-movements?limit=50')])
      setParts(p ?? [])
      setMovements(m ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const submitMov = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      await api.post(`/parts/${mov.part_id}/movements`, {
        branch_id: Number(mov.branch_id),
        to_branch_id: Number(mov.to_branch_id),
        movement_type: mov.movement_type,
        qty: Number(mov.qty),
        notes: mov.notes,
      })
      toast.ok('Movimiento de Kardex registrado')
      setOpenMov(false)
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Repuestos y Kardex"
        subtitle="Control de inventario por sucursal y trazabilidad de consumos (RF-14)"
        icon={<Boxes className="size-5" />}
        actions={
          can('admin', 'bodeguero', 'mecanico') && (
            <Button icon={<ArrowLeftRight className="size-4" />} onClick={() => { setErr(null); setOpenMov(true) }}>
              Registrar movimiento
            </Button>
          )
        }
      />

      {loading ? <Spinner /> : (
        <div className="grid gap-6 lg:grid-cols-2">
          <Card title="Catálogo de repuestos" padded={false}>
            <div className="overflow-x-auto">
              <table className="table-base">
                <thead>
                  <tr>
                    <th>SKU / Repuesto</th>
                    <th>Precio venta</th>
                    <th>Stock Total</th>
                    <th>Mínimo</th>
                  </tr>
                </thead>
                <tbody>
                  {parts.map((p) => (
                    <tr key={p.id}>
                      <td>
                        <div className="font-medium text-slate-900">{p.name}</div>
                        <div className="font-mono text-xs text-slate-500">{p.sku} · {p.category}</div>
                      </td>
                      <td>{money(p.sale_price)}</td>
                      <td>
                        <Badge tone={Number(p.total_stock) <= Number(p.min_stock) ? 'amber' : 'emerald'}>
                          {p.total_stock} {p.unit}
                        </Badge>
                      </td>
                      <td className="text-xs text-slate-500">{p.min_stock}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>

          <Card title="Últimos movimientos de Kardex" padded={false}>
            <div className="overflow-x-auto">
              <table className="table-base">
                <thead>
                  <tr>
                    <th>Repuesto</th>
                    <th>Tipo</th>
                    <th>Cant.</th>
                    <th>Saldo</th>
                    <th>Fecha</th>
                  </tr>
                </thead>
                <tbody>
                  {movements.map((m) => (
                    <tr key={m.id}>
                      <td>
                        <div className="font-medium text-slate-800">{m.part_name}</div>
                        <div className="text-xs text-slate-500">{m.branch_name}</div>
                      </td>
                      <td><Badge tone={Number(m.qty) >= 0 ? 'emerald' : 'amber'}>{m.movement_type}</Badge></td>
                      <td className="font-mono">{m.qty}</td>
                      <td className="font-mono font-semibold">{m.stock_after}</td>
                      <td className="text-xs text-slate-500">{dateTime(m.created_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>
        </div>
      )}

      <Modal open={openMov} onClose={() => setOpenMov(false)} title="Movimiento de inventario">
        <form onSubmit={submitMov} className="space-y-4">
          <ErrorBox message={err} />
          <Field label="Repuesto">
            <Select required value={mov.part_id} onChange={(e) => setMov({ ...mov, part_id: e.target.value })}>
              <option value="">Seleccione…</option>
              {parts.map((p) => <option key={p.id} value={p.id}>{p.sku} — {p.name}</option>)}
            </Select>
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Tipo de movimiento">
              <Select value={mov.movement_type} onChange={(e) => setMov({ ...mov, movement_type: e.target.value })}>
                <option value="entrada">Entrada (compra)</option>
                <option value="salida">Salida manual</option>
                <option value="devolucion">Devolución</option>
                <option value="traslado">Traslado entre sucursales</option>
              </Select>
            </Field>
            <Field label="Cantidad"><Input type="number" step="0.01" min="0.01" required value={mov.qty} onChange={(e) => setMov({ ...mov, qty: e.target.value })} /></Field>
          </div>
          <Field label="Notas"><Input value={mov.notes} onChange={(e) => setMov({ ...mov, notes: e.target.value })} placeholder="Motivo o factura de proveedor" /></Field>
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpenMov(false)}>Cancelar</Button>
            <Button type="submit" icon={<Plus className="size-4" />}>Registrar</Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
