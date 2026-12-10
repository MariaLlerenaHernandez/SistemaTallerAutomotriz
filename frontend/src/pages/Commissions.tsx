import { useEffect, useState } from 'react'
import { HandCoins } from 'lucide-react'
import { api } from '../lib/api'
import { money } from '../lib/format'
import { Badge, Card, PageHeader, Spinner } from '../components/ui'

export default function Commissions() {
  const [report, setReport] = useState<any>(null)
  const [rules, setRules] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([api.get('/commissions/report'), api.get('/commissions/rules').catch(() => [])])
      .then(([rep, r]) => {
        setReport(rep)
        setRules(r ?? [])
      })
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="space-y-6 animate-in">
      <PageHeader title="Comisiones de mecánicos" subtitle="Cálculo por porcentaje bruto, fijo o porcentaje neto" icon={<HandCoins className="size-5" />} />
      {loading ? <Spinner /> : (
        <div className="grid gap-6 lg:grid-cols-2">
          <Card title={`Resumen (${report?.from ?? ''} al ${report?.to ?? ''})`} padded={false}>
            <table className="table-base">
              <thead>
                <tr><th>Mecánico</th><th>Ítems</th><th>Facturado</th><th>Comisión</th></tr>
              </thead>
              <tbody>
                {(report?.mechanics ?? []).length === 0 ? (
                  <tr><td colSpan={4} className="text-center text-slate-500">Sin ítems completados en el período.</td></tr>
                ) : (report?.mechanics ?? []).map((m: any) => (
                  <tr key={m.mechanic_id}>
                    <td className="font-medium">{m.mechanic_name}</td>
                    <td>{m.items_count}</td>
                    <td>{money(m.gross_total)}</td>
                    <td className="font-semibold text-brand-700">{money(m.commission_total)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </Card>

          <Card title="Reglas configuradas" padded={false}>
            <table className="table-base">
              <thead>
                <tr><th>Mecánico</th><th>Servicio</th><th>Tipo</th><th>Valor</th></tr>
              </thead>
              <tbody>
                {rules.map((r) => (
                  <tr key={r.id}>
                    <td>{r.mechanic_name}</td>
                    <td className="text-xs text-slate-500">{r.service_name || 'General'}</td>
                    <td><Badge>{r.rule_type}</Badge></td>
                    <td className="font-mono font-semibold">{r.rule_type === 'fijo' ? money(r.value) : `${r.value}%`}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </Card>
        </div>
      )}
    </div>
  )
}
