'use client';

import { useState } from 'react';
import { inviteUser, User, ApiError } from '@/services/users';

interface Props {
  onUserAdded: (user: User) => void;
}

export default function AddUserForm({ onUserAdded }: Props) {
  const [name, setName] = useState('');
  const [phone, setPhone] = useState('');
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [warning, setWarning] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFieldErrors({});
    setWarning('');
    setError('');
    setLoading(true);
    try {
      const resp = await inviteUser({ name, whatsapp_phone: phone });
      setName('');
      setPhone('');
      if (resp.whatsapp_warning) setWarning(resp.whatsapp_warning);
      onUserAdded(resp.user);
    } catch (err) {
      const apiErr = err as ApiError;
      setError(apiErr.error ?? 'Erro ao adicionar usuário');
      if (apiErr.fields) setFieldErrors(apiErr.fields);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-3">
      <h3 className="section-title">Adicionar colaborador</h3>
      <form onSubmit={handleSubmit}>
        <div className="flex flex-col sm:flex-row gap-3">
          <div className="flex-1">
            <input
              type="text"
              className="input-field"
              placeholder="Nome do colaborador"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
            {fieldErrors.name && <p className="field-error">{fieldErrors.name}</p>}
          </div>
          <div className="flex-1">
            <input
              type="tel"
              className="input-field"
              placeholder="+5511999999999"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              required
            />
            {fieldErrors.whatsapp_phone && (
              <p className="field-error">{fieldErrors.whatsapp_phone}</p>
            )}
          </div>
          <button type="submit" disabled={loading} className="btn-primary shrink-0">
            {loading ? 'Adicionando...' : '+ Adicionar'}
          </button>
        </div>
      </form>

      {/* FR-009: WhatsApp failure warning — user was still created */}
      {warning && (
        <div className="alert-warning">
          <span>⚠️</span>
          <span>{warning}</span>
        </div>
      )}
      {error && <p className="alert-error">{error}</p>}
    </div>
  );
}
