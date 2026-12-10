import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { AlertTriangle, ArrowRight, CheckCircle2, FileSignature, FileText, Flag, Plus, Send, UserCheck, Wrench } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { ORDER_STATUS_META, STAGE_OWNER, dateTime, errMsg, money } from '../lib/format'
import { Badge, Button, Card, ErrorBox, Input, Notice, PageHeader, Select, Spinner, Textarea, useToast } from '../components/ui'

export default function OrderDetail() {
  const { id } = useParams()
  const { can } = useAuth()
  const toast = useToast()
  const [order, setOrder] = useState<any>(null)
  const [notes, setNotes] = useState<any[]>([])
  const [quotes, setQuotes] = useState<any[]>([])
  const [billable, setBillable] = useState<any[]>([])
  const [services, setServices] = useState<any[]>([])
  const [parts, setParts] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)

  const [statusNote, setStatusNote] = useState('')
  const [finding, setFinding] = useState('')
  const [workPerf, setWorkPerf] = useState('')
  const [signPass, setSignPass] = useState('')
  const [selectedService, setSelectedService] = useState('')
  const [selectedPart, setSelectedPart] = useState('')

  const load = async () => {
    setLoading(true)
    try {
      const [o, n, q, sc, pt, b] = await Promise.all([
        api.get(`/orders/${id}`),
        api.get(`/orders/${id}/notes`).catch(() => []),
        api.get(`/orders/${id}/quotes`).catch(() => []),
        api.get('/catalog/services').catch(() => []),
        api.get('/parts').catch(() => []),
        can('admin', 'recepcion', 'auditor') ? api.get(`/orders/${id}/billable`).catch(() => []) : Promise.resolve([]),
      ])
      setOrder(o)
      setNotes(n ?? [])
      setQuotes(q ?? [])
      setServices(sc ?? [])
      setParts(pt ?? [])
      setBillable(b ?? [])
    } catch (e) {
      setErr(errMsg(e))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [id])

  const moveStatus = async (status: string) => {
    try {
      await api.post(`/orders/${id}/status`, { status, note: statusNote })
      toast.ok(`Orden movida a ${ORDER_STATUS_META[status]?.label ?? status}`)
      setStatusNote('')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  const addNote = async () => {
    if (!finding.trim()) return
    try {
      await api.post(`/orders/${id}/notes`, { findings: finding, work_performed: workPerf })
      toast.ok('Nota técnica guardada')
      setFinding('')
      setWorkPerf('')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  const signNote = async (noteId: number) => {
    const pw = signPass || prompt('Ingrese su contraseña para firmar (RN-01):') || ''
    if (!pw) return
    try {
      await api.post(`/notes/${noteId}/sign`, { password: pw })
      toast.ok('Nota firmada con SHA-256 (ahora es inmutable)')
      setSignPass('')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  const createQuote = async () => {
    try {
      const items: any[] = []
      if (selectedService) items.push({ service_id: Number(selectedService), qty: 1 })
      if (selectedPart) items.push({ part_id: Number(selectedPart), qty: 1 })
      if (items.length === 0) return toast.err('Seleccione un servicio o repuesto')
      await api.post(`/orders/${id}/quotes`, { title: `Presupuesto ${order.order_number}`, items })
      toast.ok('Presupuesto creado')
      setSelectedService('')
      setSelectedPart('')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  const sendQuote = async (qid: number) => {
    try {
      await api.post(`/quotes/${qid}/send`)
      toast.ok('Presupuesto enviado al cliente')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  const approveQuote = async (qid: number) => {
    try {
      await api.post(`/quotes/${qid}/approve`, { method: 'presencial', signed_by_name: order.customer_name })
      toast.ok('Presupuesto aprobado')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  const completeItem = async (itemId: number) => {
    try {
      const r = await api.post(`/quote-items/${itemId}/complete`)
      const cnt = (r.consumed_parts ?? []).length
      toast.ok(cnt > 0 ? `Ítem completado · ${cnt} repuesto(s) descontados del Kardex` : 'Ítem completado')
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  if (loading) return <Spinner />
  if (!order) return <ErrorBox message={err ?? 'Orden no encontrada'} />

  const st = ORDER_STATUS_META[order.status] ?? { label: order.status, tone: 'slate' }
  const nextStatuses: string[] = order.next_statuses ?? []
  const trackSteps = ['ingresado', 'en_diagnostico', 'presupuesto_enviado', 'aprobado', 'en_reparacion', 'control_calidad', 'listo_entrega', 'entregado']
  const curIdx = trackSteps.indexOf(order.status)
  const stageInfo = STAGE_OWNER[order.status] ?? { owner: 'Equipo', action: 'Continuar flujo' }
  const recommendedNext = stageInfo.nextStatus && nextStatuses.includes(stageInfo.nextStatus) ? stageInfo.nextStatus : null

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title={`${order.order_number} · ${order.plate}`}
        subtitle={`${order.brand} ${order.model} (${order.year}) · Cliente: ${order.customer_name} · ${order.bay_name}`}
        icon={<Wrench className="size-5" />}
        actions={
          <>
            {can('admin', 'recepcion') && billable.length > 0 && (
              <Link to={`/facturacion?order_id=${order.id}`}>
                <Button size="sm" variant="primary" icon={<FileText className="size-4" />}>
                  Facturar orden ({billable.length})
                </Button>
              </Link>
            )}
            <Badge tone={st.tone} className="px-3 py-1 text-sm">{st.label}</Badge>
          </>
        }
      />

      {/* Pista de progreso Pit-Stop con responsable por etapa */}
      {order.status !== 'cancelado' && (
        <Card className="overflow-x-auto">
          <div className="flex min-w-[740px] items-center justify-between gap-2">
            {trackSteps.map((step, i) => {
              const done = curIdx > i || order.status === 'entregado'
              const current = curIdx === i && order.status !== 'entregado'
              const meta = ORDER_STATUS_META[step]
              const owner = STAGE_OWNER[step]?.owner ?? ''
              return (
                <div key={step} className="flex flex-1 items-center gap-2">
                  <div className="flex flex-col items-center text-center">
                    <div
                      className={`grid size-8 place-items-center rounded-full text-xs font-black transition-all duration-200 ${
                        current
                          ? 'scale-110 bg-brand-600 text-white ring-4 ring-brand-200'
                          : done
                            ? 'bg-carbon-900 text-white'
                            : 'bg-slate-100 text-slate-400'
                      }`}
                    >
                      {step === 'entregado' ? <Flag className="size-3.5" /> : i + 1}
                    </div>
                    <span className={`mt-1.5 text-[10px] font-bold ${current ? 'text-brand-700' : done ? 'text-slate-800' : 'text-slate-400'}`}>
                      {meta?.label ?? step}
                    </span>
                    <span className="text-[9px] text-slate-400">{owner}</span>
                  </div>
                  {i < trackSteps.length - 1 && (
                    <div className={`h-1 flex-1 rounded-full transition-colors ${done ? 'bg-carbon-900' : 'bg-slate-200'}`} />
                  )}
                </div>
              )
            })}
          </div>
        </Card>
      )}

      {/* Guía clara de "Siguiente paso y Responsable" */}
      <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-300 bg-white p-4 shadow-xs">
        <div className="flex items-start gap-3">
          <div className="grid size-10 shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-700 ring-1 ring-brand-200">
            <UserCheck className="size-5" />
          </div>
          <div>
            <p className="text-xs font-bold tracking-wider text-brand-700 uppercase">Turno actual: {stageInfo.owner}</p>
            <p className="mt-0.5 text-sm font-medium text-slate-800">{stageInfo.action}</p>
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          {order.status === 'listo_entrega' && can('admin', 'recepcion') && billable.length > 0 && (
            <Link to={`/facturacion?order_id=${order.id}`}>
              <Button size="sm" icon={<FileText className="size-4" />}>Cobrar y entregar en Facturación</Button>
            </Link>
          )}
          {recommendedNext && can('admin', 'recepcion', 'mecanico', 'bodeguero') && (
            <Button
              size="sm"
              variant={order.status === 'listo_entrega' && billable.length > 0 ? 'secondary' : 'primary'}
              icon={<ArrowRight className="size-4" />}
              onClick={() => moveStatus(recommendedNext)}
            >
              Siguiente: {ORDER_STATUS_META[recommendedNext]?.label ?? recommendedNext}
            </Button>
          )}
        </div>
      </div>

      {(order.vehicle_alerts ?? []).length > 0 && (
        <Notice tone="amber">
          <span className="flex items-center gap-2 font-medium">
            <AlertTriangle className="size-4" /> Alertas del vehículo: {order.vehicle_alerts.join(' · ')}
          </span>
        </Notice>
      )}

      <div className="grid gap-6 lg:grid-cols-3">
        <Card title="Control de estados de la orden" className="lg:col-span-2">
          <p className="text-sm text-slate-700"><strong>Motivo de ingreso:</strong> {order.entry_reason}</p>
          <p className="mt-1 text-xs text-slate-500">Mecánico: {order.mechanic_name} · Km ingreso: {order.entry_mileage}</p>

          {nextStatuses.length > 0 && can('admin', 'recepcion', 'mecanico', 'bodeguero') && (
            <div className="mt-4 space-y-3 rounded-xl bg-slate-50 p-4">
              <Input value={statusNote} onChange={(e) => setStatusNote(e.target.value)} placeholder="Nota opcional del cambio de estado…" />
              <div className="flex flex-wrap gap-2">
                {nextStatuses.map((ns) => (
                  <Button
                    key={ns}
                    size="sm"
                    variant={ns === 'cancelado' ? 'danger' : 'secondary'}
                    icon={<ArrowRight className="size-3.5" />}
                    onClick={() => moveStatus(ns)}
                  >
                    Pasar a: {ORDER_STATUS_META[ns]?.label ?? ns}
                  </Button>
                ))}
              </div>
            </div>
          )}

          <div className="mt-5">
            <p className="mb-2 text-xs font-semibold text-slate-500 uppercase">Historial de transiciones</p>
            <div className="space-y-2">
              {(order.status_log ?? []).map((l: any) => (
                <div key={l.id} className="flex items-center justify-between border-b border-slate-100 pb-2 text-xs">
                  <div>
                    <span className="font-semibold text-slate-800">{l.from_status ? `${l.from_status} → ` : ''}{l.to_status}</span>
                    {l.note && <span className="ml-2 text-slate-500">({l.note})</span>}
                  </div>
                  <span className="text-slate-400">{l.changed_by_name} · {dateTime(l.changed_at)}</span>
                </div>
              ))}
            </div>
          </div>
        </Card>

        <Card title="Notas técnicas (RN-01)">
          {can('admin', 'mecanico') && (
            <div className="mb-4 space-y-2">
              <Textarea rows={2} value={finding} onChange={(e) => setFinding(e.target.value)} placeholder="Hallazgos técnicos…" />
              <Input value={workPerf} onChange={(e) => setWorkPerf(e.target.value)} placeholder="Trabajo realizado…" />
              <Button size="sm" icon={<Plus className="size-3.5" />} onClick={addNote}>Agregar nota</Button>
            </div>
          )}
          <div className="space-y-3">
            {notes.map((n) => (
              <div key={n.id} className="rounded-lg border border-slate-200 p-3 text-xs">
                <p className="font-semibold text-slate-800">{n.findings}</p>
                {n.work_performed && <p className="mt-1 text-slate-600">{n.work_performed}</p>}
                <div className="mt-2 flex items-center justify-between text-slate-400">
                  <span>{n.author_name}</span>
                  {n.signed ? (
                    <Badge tone="emerald">Firmada · {String(n.signature_hash).slice(0, 8)}</Badge>
                  ) : (
                    can('admin', 'mecanico') && (
                      <Button size="sm" variant="outline" icon={<FileSignature className="size-3.5" />} onClick={() => signNote(n.id)}>
                        Firmar
                      </Button>
                    )
                  )}
                </div>
              </div>
            ))}
          </div>
        </Card>
      </div>

      <Card
        title="Presupuestos y consumo de repuestos (RF-07 / RF-14)"
        actions={
          can('admin', 'recepcion', 'mecanico') && (
            <div className="flex flex-wrap items-center gap-2">
              <Select value={selectedService} onChange={(e) => setSelectedService(e.target.value)} className="w-52">
                <option value="">+ Servicio del catálogo…</option>
                {services.map((s) => (
                  <option key={s.id} value={s.id}>{s.name} ({money(s.labor_price)})</option>
                ))}
              </Select>
              <Select value={selectedPart} onChange={(e) => setSelectedPart(e.target.value)} className="w-52">
                <option value="">+ Repuesto…</option>
                {parts.map((p) => (
                  <option key={p.id} value={p.id}>{p.name} ({money(p.sale_price)})</option>
                ))}
              </Select>
              <Button size="sm" icon={<Plus className="size-3.5" />} onClick={createQuote}>Crear presupuesto</Button>
            </div>
          )
        }
      >
        {quotes.length === 0 ? (
          <p className="text-sm text-slate-500">Aún no hay presupuestos para esta orden.</p>
        ) : (
          <div className="space-y-4">
            {quotes.map((q) => (
              <div key={q.id} className="rounded-xl border border-slate-200 p-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <h4 className="font-semibold text-slate-900">{q.title}</h4>
                    <p className="text-xs text-slate-500">
                      Estado: <strong>{q.status}</strong> · Total: <strong>{money(q.totals?.total)}</strong> · Aprobado: <strong>{money(q.totals?.approved_total)}</strong>
                    </p>
                  </div>
                  <div className="flex gap-2">
                    {q.status === 'borrador' && (
                      <Button size="sm" variant="secondary" icon={<Send className="size-3.5" />} onClick={() => sendQuote(q.id)}>Enviar</Button>
                    )}
                    {(q.status === 'borrador' || q.status === 'enviado') && can('admin', 'recepcion') && (
                      <Button size="sm" icon={<CheckCircle2 className="size-3.5" />} onClick={() => approveQuote(q.id)}>Aprobar</Button>
                    )}
                  </div>
                </div>
                <table className="table-base mt-3">
                  <thead>
                    <tr>
                      <th>Descripción</th>
                      <th>Tipo</th>
                      <th>Cant.</th>
                      <th>Precio Unit.</th>
                      <th>Estado</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {(q.items ?? []).map((it: any) => (
                      <tr key={it.id}>
                        <td>{it.description}</td>
                        <td><Badge>{it.item_type}</Badge></td>
                        <td>{it.qty}</td>
                        <td>{money(it.unit_price)}</td>
                        <td><Badge tone={it.status === 'completado' ? 'emerald' : it.status === 'aprobado' ? 'brand' : 'slate'}>{it.status}</Badge></td>
                        <td className="text-right">
                          {it.status === 'aprobado' && can('admin', 'mecanico', 'bodeguero') && (
                            <Button size="sm" variant="outline" onClick={() => completeItem(it.id)}>Completar y descontar stock</Button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  )
}
