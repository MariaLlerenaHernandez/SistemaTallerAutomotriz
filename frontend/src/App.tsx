import { lazy, type ReactNode } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { ShieldAlert } from 'lucide-react'
import { useAuth, type Role } from './lib/auth'
import Layout from './components/Layout'
import { Empty, Spinner } from './components/ui'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'

const Orders = lazy(() => import('./pages/Orders'))
const OrderDetail = lazy(() => import('./pages/OrderDetail'))
const Vehicles = lazy(() => import('./pages/Vehicles'))
const Customers = lazy(() => import('./pages/Customers'))
const Inventory = lazy(() => import('./pages/Inventory'))
const Billing = lazy(() => import('./pages/Billing'))
const Cash = lazy(() => import('./pages/Cash'))
const Commissions = lazy(() => import('./pages/Commissions'))
const Reports = lazy(() => import('./pages/Reports'))
const Notifications = lazy(() => import('./pages/Notifications'))
const AdminPanel = lazy(() => import('./pages/AdminPanel'))
const Profile = lazy(() => import('./pages/Profile'))

function Guard({ roles, children }: { roles: Role[]; children: ReactNode }) {
  const { can } = useAuth()
  if (!can(...roles)) {
    return (
      <Empty icon={<ShieldAlert className="size-6" />} title="Acceso restringido">
        Su rol no tiene permisos para este módulo (control de acceso basado en roles).
      </Empty>
    )
  }
  return <>{children}</>
}

export default function App() {
  const { user, loading } = useAuth()
  if (loading) return <Spinner label="Iniciando SIGO-Taller…" />
  if (!user) return <Login />

  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Dashboard />} />
        <Route path="ordenes" element={<Orders />} />
        <Route path="ordenes/:id" element={<OrderDetail />} />
        <Route path="vehiculos" element={<Vehicles />} />
        <Route path="clientes" element={<Customers />} />
        <Route path="inventario" element={<Guard roles={['admin', 'recepcion', 'mecanico', 'bodeguero', 'auditor']}><Inventory /></Guard>} />
        <Route path="facturacion" element={<Guard roles={['admin', 'recepcion', 'auditor']}><Billing /></Guard>} />
        <Route path="caja" element={<Guard roles={['admin', 'recepcion', 'auditor']}><Cash /></Guard>} />
        <Route path="comisiones" element={<Guard roles={['admin', 'auditor', 'mecanico']}><Commissions /></Guard>} />
        <Route path="reportes" element={<Guard roles={['admin', 'auditor', 'recepcion', 'mecanico']}><Reports /></Guard>} />
        <Route path="notificaciones" element={<Guard roles={['admin', 'recepcion']}><Notifications /></Guard>} />
        <Route path="admin/:tab" element={<Guard roles={['admin', 'auditor']}><AdminPanel /></Guard>} />
        <Route path="perfil" element={<Profile />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
