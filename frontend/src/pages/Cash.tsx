import { useEffect, useState, type FormEvent } from 'react'
import { Lock, Unlock, Wallet } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { dateTime, errMsg, money } from '../lib/format'
import { Badge, Button, Card, ErrorBox, Field, Input, Notice, PageHeader, Spinner, useToast } from '../components/ui'

export default function Cash() {
  const { can } = useAuth()
  const toast = useToast()
  const [cur, setCur] = useState<any>(null)
  const [sessions, setSessions] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [amount, setAmount] = useState('100')
  const [err, setErr] = useState<string | null>(null)

  const load = async () => {
    setLoading(true)
    try {
      const [c, s] = await Promise.all([api.get('/cash/current'), api.get('/cash/sessions')])
      setCur(c)
      setSessions(s ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const openCash = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      await api.post('/cash/open', { branch_id: 1, opening_amount: Number(amount) })
      toast.ok('Caja abierta')
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  const closeCash = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      const r = await api.post('/cash/close', { counted_amount: Number(amount) })
      toast.ok(`Caja cerrada · Diferencia: ${money(r.difference)}`)
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader title="Caja ciega (RN-02)" subtitle="El total teórico se calcula y revela únicamente al cerrar la sesión" icon={<Wallet className="size-5" />} />
      {loading ? <Spinner /> : (
        <div className="grid gap-6 lg:grid-cols-3">
          <Card title={cur?.open ? 'Sesión de caja abierta' : 'Abrir sesión de caja'}>
            <ErrorBox message={err} />
            {cur?.open ? (
              <form onSubmit={closeCash} className="mt-3 space-y-4">
                <Notice tone="brand">
                  Apertura: <strong>{money(cur.opening_amount)}</strong> desde {dateTime(cur.opened_at)}
                </Notice>
                <Field label="Conteo físico en efectivo ($)">
                  <Input type="number" step="0.01" required value={amount} onChange={(e) => setAmount(e.target.value)} />
                </Field>
                {can('admin', 'recepcion') && (
                  <Button type="submit" variant="danger" className="w-full" icon={<Lock className="size-4" />}>Cerrar caja y revelar arqueo</Button>
                )}
              </form>
            ) : (
              <form onSubmit={openCash} className="mt-3 space-y-4">
                <Field label="Fondo inicial de caja ($)">
                  <Input type="number" step="0.01" required value={amount} onChange={(e) => setAmount(e.target.value)} />
                </Field>
                {can('admin', 'recepcion') && (
                  <Button type="submit" className="w-full" icon={<Unlock className="size-4" />}>Abrir caja</Button>
                )}
              </form>
            )}
          </Card>

          <Card title="Historial de cierres" className="lg:col-span-2" padded={false}>
            <div className="overflow-x-auto">
              <table className="table-base">
                <thead>
                  <tr>
                    <th>Cajero</th>
                    <th>Apertura</th>
                    <th>Contado</th>
                    <th>Teórico</th>
                    <th>Diferencia</th>
                    <th>Estado</th>
                  </tr>
                </thead>
                <tbody>
                  {sessions.map((s) => (
                    <tr key={s.id}>
                      <td>{s.user_name}</td>
                      <td>{money(s.opening_amount)}</td>
                      <td>{s.status === 'cerrada' ? money(s.counted_amount) : '—'}</td>
                      <td>{s.status === 'cerrada' ? money(s.expected_amount) : 'Oculto'}</td>
                      <td className="font-semibold">{s.status === 'cerrada' ? money(s.difference) : '—'}</td>
                      <td><Badge tone={s.status === 'abierta' ? 'brand' : 'slate'}>{s.status}</Badge></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>
        </div>
      )}
    </div>
  )
}
