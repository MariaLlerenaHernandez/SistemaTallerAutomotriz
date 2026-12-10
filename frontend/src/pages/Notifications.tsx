import { useEffect, useState } from 'react'
import { Bell, Play } from 'lucide-react'
import { api } from '../lib/api'
import { dateTime, errMsg } from '../lib/format'
import { Badge, Button, Card, PageHeader, Spinner, useToast } from '../components/ui'

export default function Notifications() {
  const toast = useToast()
  const [rows, setRows] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  const load = async () => {
    setLoading(true)
    try {
      setRows((await api.get('/notifications')) ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const runWorker = async () => {
    try {
      const r = await api.post('/notifications/run')
      toast.ok(`Seguimientos enviados: ${r.sent ?? 0}`)
      load()
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Notificaciones multicanal"
        subtitle="Historial de avisos de ingreso, entrega y recordatorios al cliente"
        icon={<Bell className="size-5" />}
        actions={<Button size="sm" icon={<Play className="size-4" />} onClick={runWorker}>Ejecutar recordatorios</Button>}
      />
      <Card padded={false}>
        {loading ? <Spinner /> : (
          <table className="table-base">
            <thead><tr><th>Cliente</th><th>Canal</th><th>Tipo</th><th>Mensaje</th><th>Estado</th><th>Fecha</th></tr></thead>
            <tbody>
              {rows.map((n) => (
                <tr key={n.id}>
                  <td>
                    <div className="font-medium">{n.customer_name || '—'}</div>
                    <div className="text-xs text-slate-500">{n.recipient}</div>
                  </td>
                  <td><Badge>{n.channel}</Badge></td>
                  <td className="text-xs">{n.kind}</td>
                  <td className="max-w-md text-xs text-slate-700">{n.message}</td>
                  <td><Badge tone={n.status === 'enviado' ? 'emerald' : 'rose'}>{n.status}</Badge></td>
                  <td className="text-xs text-slate-500">{dateTime(n.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Card>
    </div>
  )
}
