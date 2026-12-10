import { useState, type FormEvent } from 'react'
import { KeyRound, Shield } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { ROLE_LABEL, errMsg } from '../lib/format'
import { Badge, Button, Card, ErrorBox, Field, Input, Notice, PageHeader, useToast } from '../components/ui'

export default function Profile() {
  const { user } = useAuth()
  const toast = useToast()
  const [curPw, setCurPw] = useState('')
  const [newPw, setNewPw] = useState('')
  const [mfaSecret, setMfaSecret] = useState<{ secret: string; otpauth_url: string } | null>(null)
  const [mfaCode, setMfaCode] = useState('')
  const [err, setErr] = useState<string | null>(null)

  const changePw = async (e: FormEvent) => {
    e.preventDefault()
    setErr(null)
    try {
      await api.post('/auth/change-password', { current_password: curPw, new_password: newPw })
      toast.ok('Contraseña actualizada')
      setCurPw('')
      setNewPw('')
    } catch (e2) {
      setErr(errMsg(e2))
    }
  }

  const setupMFA = async () => {
    try {
      setMfaSecret(await api.post('/auth/mfa/setup'))
    } catch (e2) {
      toast.err(errMsg(e2))
    }
  }

  const enableMFA = async () => {
    try {
      await api.post('/auth/mfa/enable', { code: mfaCode })
      toast.ok('MFA activado correctamente')
      setMfaSecret(null)
      setMfaCode('')
    } catch (e2) {
      toast.err(errMsg(e2))
    }
  }

  if (!user) return null
  return (
    <div className="space-y-6 animate-in">
      <PageHeader title="Mi perfil y seguridad" subtitle={`${user.full_name} · ${user.email}`} icon={<Shield className="size-5" />} />
      <div className="grid gap-6 lg:grid-cols-2">
        <Card title="Cambiar contraseña">
          <form onSubmit={changePw} className="space-y-4">
            <ErrorBox message={err} />
            <Field label="Rol asignado"><Badge tone="brand">{ROLE_LABEL[user.role]}</Badge></Field>
            <Field label="Contraseña actual"><Input type="password" required value={curPw} onChange={(e) => setCurPw(e.target.value)} /></Field>
            <Field label="Nueva contraseña" hint="Mínimo 8 caracteres, mayúsculas, minúsculas y números"><Input type="password" required value={newPw} onChange={(e) => setNewPw(e.target.value)} /></Field>
            <Button type="submit">Actualizar contraseña</Button>
          </form>
        </Card>

        <Card title="Autenticación de dos factores (MFA TOTP)">
          {user.mfa_enabled ? (
            <Notice tone="emerald">MFA TOTP está activo en su cuenta.</Notice>
          ) : (
            <div className="space-y-4">
              <p className="text-sm text-slate-600">Proteja su cuenta vinculando Google Authenticator o Authy.</p>
              {!mfaSecret ? (
                <Button variant="outline" icon={<KeyRound className="size-4" />} onClick={setupMFA}>Generar secreto MFA</Button>
              ) : (
                <div className="space-y-3 rounded-xl bg-slate-50 p-4">
                  <p className="text-xs text-slate-600">Clave secreta TOTP:</p>
                  <code className="block rounded bg-white p-2 font-mono text-sm font-bold text-slate-900">{mfaSecret.secret}</code>
                  <Field label="Código de 6 dígitos generado por su app">
                    <Input maxLength={6} value={mfaCode} onChange={(e) => setMfaCode(e.target.value)} placeholder="000000" />
                  </Field>
                  <Button onClick={enableMFA}>Confirmar y activar MFA</Button>
                </div>
              )}
            </div>
          )}
        </Card>
      </div>
    </div>
  )
}
