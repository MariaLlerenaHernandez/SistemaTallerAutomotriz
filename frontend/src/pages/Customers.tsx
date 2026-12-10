import { useEffect, useState, type FormEvent } from 'react'
import { Plus, Search, Users } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { errMsg } from '../lib/format'
import { Badge, Button, Card, ErrorBox, Field, Input, Modal, PageHeader, Select, Spinner, useToast } from '../components/ui'

export default function Customers() {
  const { can } = useAuth()
  const toast = useToast()
  const [rows, setRows] = useState<any[]>([])
  const [q, setQ] = useState('')
  const [loading, setLoading] = useState(true)
  const [open, setOpen] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [form, setForm] = useState({ full_name: '', document_type: 'cedula', document_number: '', phone: '', email: '', city: 'Quito', preferred_channel: 'whatsapp' })

  const load = async (search = q) => {
    setLoading(true)
    try {
      setRows((await api.get(`/customers${search ? `?q=${encodeURIComponent(search)}` : ''}`)) ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load('')
  }, [])

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      await api.post('/customers', form)
      toast.ok('Cliente registrado')
      setOpen(false)
      setForm({ full_name: '', document_type: 'cedula', document_number: '', phone: '', email: '', city: 'Quito', preferred_channel: 'whatsapp' })
      load()
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  return (
    <div className="space-y-6 animate-in">
      <PageHeader
        title="Clientes"
        subtitle="Propietarios y flotas corporativas"
        icon={<Users className="size-5" />}
        actions={
          <>
            <div className="relative">
              <Search className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-slate-400" />
              <Input value={q} onChange={(e) => { setQ(e.target.value); load(e.target.value) }} placeholder="Buscar cliente o documento…" className="w-64 pl-9" />
            </div>
            {can('admin', 'recepcion') && <Button icon={<Plus className="size-4" />} onClick={() => setOpen(true)}>Nuevo cliente</Button>}
          </>
        }
      />

      <Card padded={false}>
        {loading ? <Spinner /> : (
          <div className="overflow-x-auto">
            <table className="table-base">
              <thead>
                <tr>
                  <th>Código</th>
                  <th>Nombre / Razón social</th>
                  <th>Documento</th>
                  <th>Contacto</th>
                  <th>Vehículos</th>
                  <th>Aseguradora</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((c) => (
                  <tr key={c.id}>
                    <td className="font-mono text-xs text-slate-500">{c.customer_code}</td>
                    <td className="font-medium text-slate-900">{c.full_name}</td>
                    <td className="font-mono text-xs">{c.document_number}</td>
                    <td>
                      <div className="text-xs text-slate-800">{c.phone || '—'}</div>
                      <div className="text-xs text-slate-500">{c.email || '—'}</div>
                    </td>
                    <td><Badge tone="brand">{c.vehicles_count ?? 0}</Badge></td>
                    <td className="text-xs text-slate-600">{c.insurer_name || 'Particular'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title="Nuevo cliente">
        <form onSubmit={submit} className="space-y-4">
          <ErrorBox message={err} />
          <Field label="Nombre completo o Razón social"><Input required value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} /></Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Tipo documento">
              <Select value={form.document_type} onChange={(e) => setForm({ ...form, document_type: e.target.value })}>
                <option value="cedula">Cédula</option><option value="ruc">RUC</option><option value="pasaporte">Pasaporte</option>
              </Select>
            </Field>
            <Field label="Número"><Input required value={form.document_number} onChange={(e) => setForm({ ...form, document_number: e.target.value })} /></Field>
            <Field label="Teléfono"><Input value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} /></Field>
            <Field label="Correo"><Input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></Field>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpen(false)}>Cancelar</Button>
            <Button type="submit">Guardar</Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
