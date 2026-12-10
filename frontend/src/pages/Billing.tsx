import { useEffect, useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { FileText, Plus } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { dateTime, errMsg, money } from '../lib/format'
import { Badge, Button, Card, Checkbox, ErrorBox, Field, Input, Modal, Notice, PageHeader, Select, Spinner, useToast } from '../components/ui'

interface BillItem {
  quote_item_id?: number
  description: string
  qty: number
  unit_price: number
  discount_amount: number
}

export default function Billing() {
  const { can, settings } = useAuth()
  const toast = useToast()
  const [searchParams, setSearchParams] = useSearchParams()
  const [rows, setRows] = useState<any[]>([])
  const [customers, setCustomers] = useState<any[]>([])
  const [orders, setOrders] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [open, setOpen] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  const [selectedOrderId, setSelectedOrderId] = useState('')
  const [customerId, setCustomerId] = useState('')
  const [items, setItems] = useState<BillItem[]>([{ description: 'Servicio técnico automotriz', qty: 1, unit_price: 100, discount_amount: 0 }])
  const [method, setMethod] = useState('tarjeta')
  const [payAmount, setPayAmount] = useState('115')
  const [markDelivered, setMarkDelivered] = useState(true)

  const taxRate = Number(settings.taller_iva ?? 15)

  const recalcTotal = (list: BillItem[]) => {
    const net = list.reduce((acc, it) => acc + Number(it.qty) * Number(it.unit_price) - Number(it.discount_amount || 0), 0)
    const tot = Math.round(net * (1 + taxRate / 100) * 100) / 100
    setPayAmount(tot.toFixed(2))
  }

  const loadFromOrder = async (orderId: string, orderList = orders) => {
    setSelectedOrderId(orderId)
    if (!orderId) return
    const ord = orderList.find((o) => String(o.id) === String(orderId))
    if (ord) setCustomerId(String(ord.customer_id))
    const billable: any[] = (await api.get(`/orders/${orderId}/billable`).catch(() => [])) ?? []
    if (billable.length > 0) {
      const mapped: BillItem[] = billable.map((b) => {
        const qty = Number(b.qty ?? 1)
        const price = Number(b.unit_price ?? 0)
        const discPct = Number(b.discount_pct ?? 0)
        return {
          quote_item_id: b.id,
          description: b.description,
          qty,
          unit_price: price,
          discount_amount: Math.round(qty * price * (discPct / 100) * 100) / 100,
        }
      })
      setItems(mapped)
      recalcTotal(mapped)
    } else {
      toast.err('Esa orden no tiene ítems aprobados pendientes de facturar')
    }
  }

  const load = async () => {
    setLoading(true)
    try {
      setRows((await api.get('/invoices')) ?? [])
    } finally {
      setLoading(false)
    }
  }

  const openModal = async (preOrderId = '') => {
    setErr(null)
    const [cust, ords] = await Promise.all([api.get('/customers'), api.get('/orders?limit=50')])
    const cList = cust ?? []
    const oList = (ords ?? []).filter((o: any) => o.status !== 'cancelado')
    setCustomers(cList)
    setOrders(oList)
    setOpen(true)
    if (preOrderId) {
      await loadFromOrder(preOrderId, oList)
    }
  }

  useEffect(() => {
    load()
    const oid = searchParams.get('order_id')
    if (oid && can('admin', 'recepcion')) {
      openModal(oid)
      setSearchParams({})
    }
  }, [])

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      const payments = Number(payAmount) > 0 ? [{ method, amount: Number(payAmount) }] : []
      await api.post('/invoices', {
        customer_id: Number(customerId),
        order_id: selectedOrderId ? Number(selectedOrderId) : null,
        branch_id: 1,
        mark_delivered: Boolean(selectedOrderId && markDelivered),
        items,
        payments,
      })
      toast.ok('Factura emitida con clave de acceso Módulo 11')
      setOpen(false)
      setSelectedOrderId('')
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  const subtotalNet = items.reduce((acc, it) => acc + Number(it.qty) * Number(it.unit_price) - Number(it.discount_amount || 0), 0)
  const estimatedTotal = Math.round(subtotalNet * (1 + taxRate / 100) * 100) / 100

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Facturación electrónica"
        subtitle="Carga automática desde Órdenes de Servicio, clave Módulo 11 y pagos mixtos"
        icon={<FileText className="size-5" />}
        actions={can('admin', 'recepcion') && <Button icon={<Plus className="size-4" />} onClick={() => openModal()}>Nueva factura</Button>}
      />

      <Card padded={false}>
        {loading ? <Spinner /> : (
          <div className="overflow-x-auto">
            <table className="table-base">
              <thead>
                <tr>
                  <th>Número</th>
                  <th>Orden</th>
                  <th>Cliente</th>
                  <th>Total</th>
                  <th>Pagado</th>
                  <th>Estado</th>
                  <th>Fecha</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((inv) => (
                  <tr key={inv.id}>
                    <td>
                      <div className="font-mono font-semibold text-slate-900">{inv.invoice_number}</div>
                      <div className="font-mono text-[10px] text-slate-400">{String(inv.access_key).slice(0, 22)}…</div>
                    </td>
                    <td className="font-mono text-xs font-semibold text-brand-600">{inv.order_number || 'Directa'}</td>
                    <td>{inv.customer_name}</td>
                    <td className="font-semibold tabular-nums">{money(inv.total)}</td>
                    <td className="tabular-nums">{money(inv.paid_total)}</td>
                    <td><Badge tone={inv.status === 'pagada' ? 'emerald' : inv.status === 'anulada' ? 'rose' : 'amber'}>{inv.status}</Badge></td>
                    <td className="text-xs text-slate-500">{dateTime(inv.issued_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="Emitir factura" maxWidth="max-w-xl">
        <form onSubmit={submit} className="space-y-4">
          <ErrorBox message={err} />

          <Field label="Cargar automáticamente desde Orden de Servicio (opcional)">
            <Select value={selectedOrderId} onChange={(e) => loadFromOrder(e.target.value)}>
              <option value="">Factura directa (manual)…</option>
              {orders.map((o) => (
                <option key={o.id} value={o.id}>{o.order_number} · {o.plate} — {o.customer_name} ({o.status})</option>
              ))}
            </Select>
          </Field>

          <Field label="Cliente">
            <Select required value={customerId} onChange={(e) => setCustomerId(e.target.value)}>
              <option value="">Seleccione…</option>
              {customers.map((c) => <option key={c.id} value={c.id}>{c.full_name} ({c.document_number})</option>)}
            </Select>
          </Field>

          {selectedOrderId ? (
            <div className="space-y-2 rounded-xl border border-slate-200 bg-slate-50 p-3">
              <p className="text-xs font-bold uppercase text-slate-600">Ítems cargados de la orden ({items.length})</p>
              {items.map((it, idx) => (
                <div key={idx} className="flex items-center justify-between text-xs text-slate-800">
                  <span>{it.qty} × {it.description}</span>
                  <span className="font-mono font-semibold">{money(it.qty * it.unit_price - it.discount_amount)}</span>
                </div>
              ))}
            </div>
          ) : (
            <div className="grid grid-cols-3 gap-3">
              <Field label="Concepto" className="col-span-2">
                <Input
                  required
                  value={items[0]?.description ?? ''}
                  onChange={(e) => {
                    const next = [{ ...items[0], description: e.target.value }]
                    setItems(next)
                  }}
                />
              </Field>
              <Field label="Subtotal ($)">
                <Input
                  type="number"
                  step="0.01"
                  required
                  value={items[0]?.unit_price ?? 0}
                  onChange={(e) => {
                    const next = [{ ...items[0], unit_price: Number(e.target.value) }]
                    setItems(next)
                    recalcTotal(next)
                  }}
                />
              </Field>
            </div>
          )}

          <Notice tone="slate">
            Subtotal: <strong>{money(subtotalNet)}</strong> · IVA ({taxRate}%): <strong>{money(estimatedTotal - subtotalNet)}</strong> · Total: <strong>{money(estimatedTotal)}</strong>
          </Notice>

          <div className="grid grid-cols-2 gap-3">
            <Field label="Forma de pago">
              <Select value={method} onChange={(e) => setMethod(e.target.value)}>
                <option value="tarjeta">Tarjeta</option>
                <option value="transferencia">Transferencia</option>
                <option value="efectivo">Efectivo (requiere caja abierta)</option>
              </Select>
            </Field>
            <Field label="Monto a cobrar ($)">
              <Input type="number" step="0.01" value={payAmount} onChange={(e) => setPayAmount(e.target.value)} />
            </Field>
          </div>

          {selectedOrderId && (
            <Checkbox
              label="Si la orden está Lista para entrega, marcar como Entregada al emitir"
              checked={markDelivered}
              onChange={setMarkDelivered}
            />
          )}

          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpen(false)}>Cancelar</Button>
            <Button type="submit">Emitir factura</Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
