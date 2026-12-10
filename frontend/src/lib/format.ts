import type { Role } from './auth'

export type Tone = 'slate' | 'sky' | 'emerald' | 'teal' | 'rose' | 'amber' | 'violet' | 'brand'

export const ROLE_LABEL: Record<Role, string> = {
  admin: 'Administrador',
  recepcion: 'Asesor / Caja',
  mecanico: 'Mecánico',
  bodeguero: 'Bodega / Repuestos',
  auditor: 'Auditor',
}

export const ROLE_MISSION: Record<Role, string> = {
  admin: 'Supervisión total: usuarios, catálogos, bahías, inventario, caja y auditoría.',
  recepcion: 'Atiende al cliente: recibe autos, aprueba presupuestos, cobra en caja y entrega.',
  mecanico: 'Trabaja en bahía: diagnostica, firma notas técnicas, repara y completa ítems.',
  bodeguero: 'Controla almacén: repuestos, compras, traslados, kits y despacho en Kardex.',
  auditor: 'Control financiero y cumplimiento: revisa facturas, cierres de caja, comisiones y logs.',
}

export const ORDER_STATUS_META: Record<string, { label: string; tone: Tone }> = {
  ingresado: { label: 'Ingresado', tone: 'slate' },
  en_diagnostico: { label: 'En diagnóstico', tone: 'sky' },
  presupuesto_enviado: { label: 'Presupuesto enviado', tone: 'amber' },
  aprobado: { label: 'Aprobado', tone: 'violet' },
  en_reparacion: { label: 'En reparación', tone: 'brand' },
  control_calidad: { label: 'Control calidad', tone: 'teal' },
  listo_entrega: { label: 'Listo entrega', tone: 'emerald' },
  entregado: { label: 'Entregado', tone: 'emerald' },
  cancelado: { label: 'Cancelado', tone: 'rose' },
}

export const STAGE_OWNER: Record<string, { owner: string; action: string; nextStatus?: string }> = {
  ingresado: {
    owner: 'Mecánico',
    action: 'Asignar a bahía e iniciar inspección técnica del vehículo.',
    nextStatus: 'en_diagnostico',
  },
  en_diagnostico: {
    owner: 'Mecánico / Asesor',
    action: 'Registrar hallazgos técnicos, armar presupuesto y enviarlo al cliente.',
    nextStatus: 'presupuesto_enviado',
  },
  presupuesto_enviado: {
    owner: 'Asesor / Caja',
    action: 'Confirmar aprobación del presupuesto con el cliente (presencial u OTP).',
    nextStatus: 'aprobado',
  },
  aprobado: {
    owner: 'Mecánico',
    action: 'Iniciar reparación en bahía y solicitar/descontar repuestos.',
    nextStatus: 'en_reparacion',
  },
  en_reparacion: {
    owner: 'Mecánico / Bodega',
    action: 'Completar trabajos aprobados (descuenta Kardex) y pasar a control de calidad.',
    nextStatus: 'control_calidad',
  },
  control_calidad: {
    owner: 'Mecánico',
    action: 'Verificar prueba final de calidad y dejar listo para entrega al cliente.',
    nextStatus: 'listo_entrega',
  },
  listo_entrega: {
    owner: 'Asesor / Caja',
    action: 'Generar factura de los ítems aprobados, cobrar y entregar vehículo.',
    nextStatus: 'entregado',
  },
  entregado: {
    owner: 'Finalizado',
    action: 'Orden cerrada e inmutable con garantía activa (RN-01).',
  },
  cancelado: {
    owner: 'Anulado',
    action: 'Orden cancelada; la bahía quedó liberada.',
  },
}

export const PRIORITY_TONE: Record<string, Tone> = {
  normal: 'slate',
  urgente: 'rose',
  garantia: 'violet',
}

export function money(v: unknown) {
  const n = Number(v ?? 0)
  return new Intl.NumberFormat('es-EC', { style: 'currency', currency: 'USD' }).format(Number.isFinite(n) ? n : 0)
}

export function dateTime(v: unknown) {
  if (!v) return '—'
  const d = new Date(String(v))
  if (Number.isNaN(d.getTime())) return String(v)
  return d.toLocaleString('es-EC', { dateStyle: 'short', timeStyle: 'short' })
}

export function dateOnly(v: unknown) {
  if (!v) return '—'
  const d = new Date(String(v))
  if (Number.isNaN(d.getTime())) return String(v)
  return d.toLocaleDateString('es-EC')
}

export function errMsg(err: unknown) {
  if (err instanceof Error) return err.message
  return String(err ?? 'Error inesperado')
}
