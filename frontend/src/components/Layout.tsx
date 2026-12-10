import { Suspense, useState, type ReactNode } from 'react'
import { NavLink, Outlet } from 'react-router-dom'
import {
  BarChart3,
  Bell,
  Boxes,
  Car,
  ClipboardList,
  FileText,
  Gauge,
  HandCoins,
  LayoutDashboard,
  LogOut,
  Menu,
  Settings,
  ShieldCheck,
  UserCog,
  Users,
  Wallet,
  Wrench,
  X,
} from 'lucide-react'
import { useAuth, type Role } from '../lib/auth'
import { ROLE_LABEL } from '../lib/format'
import { Avatar, Button, Spinner, cx } from './ui'

interface NavItem {
  to: string
  label: string
  icon: ReactNode
  roles?: Role[]
}

const NAV: { section: string; items: NavItem[] }[] = [
  {
    section: 'Pit-Lane · Operación',
    items: [
      { to: '/', label: 'Inicio', icon: <LayoutDashboard className="size-4" /> },
      { to: '/ordenes', label: 'Órdenes de servicio', icon: <Wrench className="size-4" /> },
      { to: '/vehiculos', label: 'Vehículos', icon: <Car className="size-4" /> },
      { to: '/clientes', label: 'Clientes', icon: <Users className="size-4" /> },
    ],
  },
  {
    section: 'Finanzas',
    items: [
      { to: '/facturacion', label: 'Facturación', icon: <FileText className="size-4" />, roles: ['admin', 'recepcion', 'auditor'] },
      { to: '/caja', label: 'Caja', icon: <Wallet className="size-4" />, roles: ['admin', 'recepcion', 'auditor'] },
      { to: '/comisiones', label: 'Comisiones', icon: <HandCoins className="size-4" />, roles: ['admin', 'auditor', 'mecanico'] },
    ],
  },
  {
    section: 'Gestión',
    items: [
      { to: '/inventario', label: 'Repuestos y Kardex', icon: <Boxes className="size-4" />, roles: ['admin', 'recepcion', 'mecanico', 'bodeguero', 'auditor'] },
      { to: '/reportes', label: 'Reportes', icon: <BarChart3 className="size-4" />, roles: ['admin', 'auditor', 'recepcion', 'mecanico'] },
      { to: '/notificaciones', label: 'Notificaciones', icon: <Bell className="size-4" />, roles: ['admin', 'recepcion'] },
    ],
  },
  {
    section: 'Administración',
    items: [
      { to: '/admin/usuarios', label: 'Usuarios y roles', icon: <UserCog className="size-4" />, roles: ['admin'] },
      { to: '/admin/catalogos', label: 'Catálogos', icon: <ClipboardList className="size-4" />, roles: ['admin'] },
      { to: '/admin/configuracion', label: 'Configuración', icon: <Settings className="size-4" />, roles: ['admin'] },
      { to: '/admin/auditoria', label: 'Auditoría', icon: <ShieldCheck className="size-4" />, roles: ['admin', 'auditor'] },
      { to: '/admin/telemetria', label: 'Telemetría', icon: <Gauge className="size-4" />, roles: ['admin', 'auditor'] },
    ],
  },
]

export default function Layout() {
  const { user, logout, can, settings } = useAuth()
  const [open, setOpen] = useState(false)

  const sidebar = (
    <aside className="flex h-full w-64 flex-col bg-carbon-900 text-slate-200 shadow-xl">
      <div className="checkered-strip-sm h-1.5 w-full opacity-90" />
      <div className="flex items-center gap-3 border-b border-white/10 px-5 py-4">
        <div className="grid size-9 place-items-center rounded-xl bg-brand-600 text-white shadow-sm ring-1 ring-brand-400/40">
          <Wrench className="size-5" />
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-1.5">
            <p className="truncate text-sm font-black tracking-tight text-white">SIGO-TALLER</p>
            <span className="rounded bg-brand-600/30 px-1.5 py-0.5 font-mono text-[10px] font-bold text-brand-300 ring-1 ring-brand-500/40">v1.2</span>
          </div>
          <p className="truncate text-[11px] text-slate-400">{String(settings.taller_nombre || 'Taller Automotriz')}</p>
        </div>
      </div>

      <nav className="flex-1 space-y-5 overflow-y-auto px-3 py-4 scrollbar-thin">
        {NAV.map((group) => {
          const visible = group.items.filter((i) => !i.roles || can(...i.roles))
          if (visible.length === 0) return null
          return (
            <div key={group.section}>
              <p className="px-3 text-[10px] font-bold tracking-widest text-slate-500 uppercase">{group.section}</p>
              <div className="mt-1.5 space-y-0.5">
                {visible.map((item) => (
                  <NavLink
                    key={item.to}
                    to={item.to}
                    end={item.to === '/'}
                    onClick={() => setOpen(false)}
                    className={({ isActive }) =>
                      cx(
                        'flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition-all duration-150',
                        isActive
                          ? 'bg-brand-600 text-white shadow-xs'
                          : 'text-slate-300 hover:translate-x-0.5 hover:bg-white/8 hover:text-white',
                      )
                    }
                  >
                    {item.icon}
                    <span>{item.label}</span>
                  </NavLink>
                ))}
              </div>
            </div>
          )
        })}
      </nav>

      {user && (
        <div className="border-t border-white/10 p-3">
          <NavLink
            to="/perfil"
            onClick={() => setOpen(false)}
            className="flex items-center gap-2.5 rounded-lg p-2 transition-colors hover:bg-white/8"
          >
            <Avatar name={user.full_name} color="#dc2626" />
            <div className="min-w-0 flex-1">
              <p className="truncate text-xs font-semibold text-white">{user.full_name}</p>
              <p className="truncate text-[11px] text-slate-400">{ROLE_LABEL[user.role]}</p>
            </div>
          </NavLink>
          <Button
            variant="ghost"
            size="sm"
            className="mt-1 w-full justify-start text-rose-400 hover:bg-rose-500/15 hover:text-rose-300"
            icon={<LogOut className="size-4" />}
            onClick={() => logout()}
          >
            Cerrar sesión
          </Button>
        </div>
      )}
    </aside>
  )

  return (
    <div className="flex min-h-screen bg-slate-100">
      <div className="hidden lg:block lg:shrink-0">{sidebar}</div>

      {open && (
        <div className="fixed inset-0 z-50 flex lg:hidden">
          <div className="fixed inset-0 bg-black/60 backdrop-blur-xs" onClick={() => setOpen(false)} />
          <div className="relative z-10 h-full">{sidebar}</div>
        </div>
      )}

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex items-center justify-between border-b border-slate-200 bg-carbon-900 px-4 py-3 text-white lg:hidden">
          <div className="flex items-center gap-2 font-black tracking-tight">
            <Wrench className="size-5 text-brand-500" /> SIGO-TALLER
          </div>
          <button type="button" onClick={() => setOpen(!open)} className="rounded-lg p-1.5 text-slate-300 hover:bg-white/10">
            {open ? <X className="size-5" /> : <Menu className="size-5" />}
          </button>
        </header>

        <main className="flex-1 p-4 sm:p-6 lg:p-8">
          <div className="mx-auto max-w-7xl">
            <Suspense fallback={<Spinner />}>
              <Outlet />
            </Suspense>
          </div>
        </main>
      </div>
    </div>
  )
}
