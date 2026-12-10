import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { ShieldCheck } from 'lucide-react'
import { api } from '../lib/api'
import { ROLE_LABEL, dateTime, errMsg, money } from '../lib/format'
import { Badge, Button, Card, Input, PageHeader, Spinner, useToast } from '../components/ui'

export default function AdminPanel() {
  const { tab } = useParams()
  const toast = useToast()
  const [data, setData] = useState<any>(null)
  const [loading, setLoading] = useState(true)
  const [settingsForm, setSettingsForm] = useState<Record<string, string>>({})

  useEffect(() => {
    setLoading(true)
    const run = async () => {
      if (tab === 'usuarios') setData(await api.get('/users'))
      else if (tab === 'catalogos') {
        const [branches, bays, services] = await Promise.all([api.get('/catalog/branches'), api.get('/catalog/bays'), api.get('/catalog/services')])
        setData({ branches, bays, services })
      } else if (tab === 'configuracion') {
        const rows: any[] = await api.get('/settings')
        setData(rows)
        const map: Record<string, string> = {}
        rows.forEach((r) => (map[r.key] = r.value))
        setSettingsForm(map)
      } else if (tab === 'auditoria') setData(await api.get('/audit?limit=100'))
      else if (tab === 'telemetria') setData(await api.get('/admin/telemetry'))
    }
    run()
      .catch((e) => toast.err(errMsg(e)))
      .finally(() => setLoading(false))
  }, [tab])

  const saveSettings = async () => {
    try {
      await api.put('/settings', settingsForm)
      toast.ok('Configuración guardada')
    } catch (e) {
      toast.err(errMsg(e))
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader title={`Administración · ${tab ?? ''}`} subtitle="Gestión del sistema, seguridad y observabilidad" icon={<ShieldCheck className="size-5" />} />
      {loading ? <Spinner /> : (
        <>
          {tab === 'usuarios' && Array.isArray(data) && (
            <Card padded={false}>
              <table className="table-base">
                <thead><tr><th>Nombre</th><th>Correo</th><th>Rol</th><th>Especialidad</th><th>Estado</th></tr></thead>
                <tbody>
                  {data.map((u: any) => (
                    <tr key={u.id}>
                      <td className="font-medium">{u.full_name}</td>
                      <td className="font-mono text-xs">{u.email}</td>
                      <td><Badge tone="brand">{ROLE_LABEL[u.role as keyof typeof ROLE_LABEL] ?? u.role}</Badge></td>
                      <td className="text-xs text-slate-500">{u.specialty || '—'}</td>
                      <td><Badge tone={u.active ? 'emerald' : 'rose'}>{u.active ? 'Activo' : 'Inactivo'}</Badge></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </Card>
          )}

          {tab === 'catalogos' && data?.services && (
            <div className="grid gap-6 lg:grid-cols-2">
              <Card title="Bahías del taller" padded={false}>
                <table className="table-base">
                  <thead><tr><th>Bahía</th><th>Sucursal</th><th>Tipo</th></tr></thead>
                  <tbody>
                    {(data.bays ?? []).map((b: any) => (
                      <tr key={b.id}><td className="font-medium">{b.name}</td><td>{b.branch_name}</td><td><Badge>{b.bay_type}</Badge></td></tr>
                    ))}
                  </tbody>
                </table>
              </Card>
              <Card title="Catálogo de servicios" padded={false}>
                <table className="table-base">
                  <thead><tr><th>Código</th><th>Servicio</th><th>Mano de obra</th></tr></thead>
                  <tbody>
                    {(data.services ?? []).map((s: any) => (
                      <tr key={s.id}><td className="font-mono text-xs">{s.code}</td><td>{s.name}</td><td>{money(s.labor_price)}</td></tr>
                    ))}
                  </tbody>
                </table>
              </Card>
            </div>
          )}

          {tab === 'configuracion' && Array.isArray(data) && (
            <Card title="Parámetros globales" actions={<Button size="sm" onClick={saveSettings}>Guardar cambios</Button>}>
              <div className="space-y-4">
                {data.map((r: any) => (
                  <div key={r.key} className="grid items-center gap-3 sm:grid-cols-3">
                    <div>
                      <p className="font-mono text-xs font-semibold text-slate-800">{r.key}</p>
                      <p className="text-xs text-slate-500">{r.description}</p>
                    </div>
                    <Input className="sm:col-span-2" value={settingsForm[r.key] ?? ''} onChange={(e) => setSettingsForm({ ...settingsForm, [r.key]: e.target.value })} />
                  </div>
                ))}
              </div>
            </Card>
          )}

          {tab === 'auditoria' && Array.isArray(data) && (
            <Card title="Log de auditoría inmutable (RNF-06)" padded={false}>
              <div className="overflow-x-auto">
                <table className="table-base">
                  <thead><tr><th>Fecha</th><th>Usuario</th><th>Acción</th><th>Entidad</th><th>Ruta</th><th>Estado</th></tr></thead>
                  <tbody>
                    {data.map((a: any) => (
                      <tr key={a.id}>
                        <td className="text-xs text-slate-500">{dateTime(a.occurred_at)}</td>
                        <td className="text-xs">{a.user_email || 'anónimo'}</td>
                        <td><Badge tone={String(a.action).includes('DENIED') || String(a.action).includes('FAILED') ? 'rose' : 'brand'}>{a.action}</Badge></td>
                        <td className="text-xs">{a.entity}</td>
                        <td className="font-mono text-xs text-slate-500">{a.method} {a.path}</td>
                        <td className="font-mono text-xs">{a.status}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </Card>
          )}

          {tab === 'telemetria' && data?.routes && (
            <Card title={`Telemetría HTTP · Uptime ${data.uptime_seconds ?? 0}s`} padded={false}>
              <table className="table-base">
                <thead><tr><th>Endpoint</th><th>Peticiones</th><th>Errores 5xx</th><th>p50 (ms)</th><th>p95 (ms)</th></tr></thead>
                <tbody>
                  {data.routes.map((r: any) => (
                    <tr key={r.route}>
                      <td className="font-mono text-xs">{r.route}</td>
                      <td>{r.count}</td>
                      <td>{r.errors}</td>
                      <td className="font-mono text-xs">{Number(r.p50_ms).toFixed(2)}</td>
                      <td className="font-mono text-xs">{Number(r.p95_ms).toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </Card>
          )}
        </>
      )}
    </div>
  )
}
