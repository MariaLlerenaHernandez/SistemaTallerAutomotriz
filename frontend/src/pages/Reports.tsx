import { useEffect, useState } from 'react'
import { BarChart3 } from 'lucide-react'
import { api } from '../lib/api'
import { ORDER_STATUS_META, money } from '../lib/format'
import { Badge, Card, PageHeader, Spinner } from '../components/ui'

export default function Reports() {
  const [orders, setOrders] = useState<any[]>([])
  const [inventory, setInventory] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([api.get('/reports/orders'), api.get('/reports/inventory').catch(() => [])])
      .then(([o, inv]) => {
        setOrders(o?.summary ?? [])
        setInventory(inv ?? [])
      })
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="space-y-6 animate-in">
      <PageHeader title="Reportes operativos" subtitle="Productividad por mecánico y valoración de inventario" icon={<BarChart3 className="size-5" />} />
      {loading ? <Spinner /> : (
        <div className="grid gap-6 lg:grid-cols-2">
          <Card title="Órdenes por mecánico y estado" padded={false}>
            <table className="table-base">
              <thead><tr><th>Mecánico</th><th>Estado</th><th>Cantidad</th></tr></thead>
              <tbody>
                {orders.map((r, i) => {
                  const st = ORDER_STATUS_META[r.status] ?? { label: r.status, tone: 'slate' }
                  return (
                    <tr key={i}>
                      <td className="font-medium">{r.mechanic_name}</td>
                      <td><Badge tone={st.tone}>{st.label}</Badge></td>
                      <td className="font-mono font-semibold">{r.count}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </Card>

          <Card title="Valoración de repuestos" padded={false}>
            <table className="table-base">
              <thead><tr><th>Repuesto</th><th>Stock</th><th>Valor costo</th></tr></thead>
              <tbody>
                {inventory.map((p, i) => (
                  <tr key={i}>
                    <td>
                      <div className="font-medium">{p.name}</div>
                      <div className="font-mono text-xs text-slate-500">{p.sku}</div>
                    </td>
                    <td>{p.total_stock}</td>
                    <td className="font-semibold">{money(p.stock_value)}</td>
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
