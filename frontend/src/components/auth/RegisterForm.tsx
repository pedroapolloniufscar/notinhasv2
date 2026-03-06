'use client';

import { useState } from 'react';
import { register, RegisterData, ApiError } from '@/services/auth';

interface Props {
  onSuccess: (token: string) => void;
}

export default function RegisterForm({ onSuccess }: Props) {
  const [form, setForm] = useState<RegisterData>({
    name: '',
    email: '',
    password: '',
    company_name: '',
    company_cnpj: '',
    whatsapp_phone: '',
    terms_accepted: false,
  });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [globalError, setGlobalError] = useState('');
  const [loading, setLoading] = useState(false);

  function set(key: keyof RegisterData, value: string | boolean) {
    setForm((prev) => ({ ...prev, [key]: value }));
    setFieldErrors((prev) => {
      const next = { ...prev };
      delete next[key as string];
      return next;
    });
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setGlobalError('');
    setFieldErrors({});
    setLoading(true);
    try {
      const data = { ...form };
      if (!data.company_cnpj) delete data.company_cnpj;
      const resp = await register(data);
      sessionStorage.setItem('token', resp.token);
      onSuccess(resp.token);
    } catch (err) {
      const apiErr = err as ApiError;
      setGlobalError(apiErr.error ?? 'Falha no cadastro');
      if (apiErr.fields) setFieldErrors(apiErr.fields);
    } finally {
      setLoading(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {/* Section: Dados pessoais */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div className="sm:col-span-2">
          <label className="label">Nome completo</label>
          <input type="text" className="input-field" placeholder="Pedro Apolloni"
            value={form.name} onChange={(e) => set('name', e.target.value)} required />
          {fieldErrors.name && <p className="field-error">{fieldErrors.name}</p>}
        </div>

        <div>
          <label className="label">E-mail</label>
          <input type="email" className="input-field" placeholder="voce@empresa.com.br"
            value={form.email} onChange={(e) => set('email', e.target.value)} required />
          {fieldErrors.email && <p className="field-error">{fieldErrors.email}</p>}
        </div>

        <div>
          <label className="label">Senha</label>
          <input type="password" className="input-field" placeholder="Mín. 8 chars (letra + número)"
            value={form.password} onChange={(e) => set('password', e.target.value)}
            required minLength={8} />
          {fieldErrors.password && <p className="field-error">{fieldErrors.password}</p>}
        </div>
      </div>

      {/* Divider */}
      <div className="flex items-center gap-3 py-1">
        <div className="flex-1 h-px bg-gray-100" />
        <span className="text-xs text-gray-400 font-medium">Dados da empresa</span>
        <div className="flex-1 h-px bg-gray-100" />
      </div>

      {/* Section: Empresa */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label className="label">Nome da empresa</label>
          <input type="text" className="input-field" placeholder="Acme Ltda"
            value={form.company_name} onChange={(e) => set('company_name', e.target.value)} required />
          {fieldErrors.company_name && <p className="field-error">{fieldErrors.company_name}</p>}
        </div>

        <div>
          <label className="label">
            CNPJ <span className="text-gray-400 font-normal">(opcional)</span>
          </label>
          <input type="text" className="input-field" placeholder="00.000.000/0000-00"
            value={form.company_cnpj} onChange={(e) => set('company_cnpj', e.target.value)} />
          {fieldErrors.company_cnpj && <p className="field-error">{fieldErrors.company_cnpj}</p>}
        </div>

        <div className="sm:col-span-2">
          <label className="label">WhatsApp</label>
          <div className="relative">
            <span className="absolute left-4 top-1/2 -translate-y-1/2 text-sm text-gray-400 select-none">
              📱
            </span>
            <input type="tel" className="input-field pl-10" placeholder="+5511999999999"
              value={form.whatsapp_phone} onChange={(e) => set('whatsapp_phone', e.target.value)} required />
          </div>
          {fieldErrors.whatsapp_phone && <p className="field-error">{fieldErrors.whatsapp_phone}</p>}
        </div>
      </div>

      {/* LGPD consent */}
      <div className={`rounded-xl p-4 border transition-colors ${
        form.terms_accepted ? 'bg-accent-50 border-accent-200' : 'bg-gray-50 border-gray-200'
      }`}>
        <label className="flex items-start gap-3 cursor-pointer">
          <input
            type="checkbox"
            className="mt-0.5 h-4 w-4 rounded border-gray-300 text-brand-500
                       focus:ring-brand-400 accent-brand-500 cursor-pointer"
            checked={form.terms_accepted}
            onChange={(e) => set('terms_accepted', e.target.checked)}
          />
          <span className="text-sm text-gray-600 leading-relaxed">
            Li e aceito os{' '}
            <a href="/terms" target="_blank" className="font-semibold text-brand-600 hover:underline">
              Termos de Uso
            </a>{' '}
            e a{' '}
            <a href="/privacy" target="_blank" className="font-semibold text-brand-600 hover:underline">
              Política de Privacidade
            </a>
            , incluindo o tratamento de dados pessoais conforme a LGPD.
          </span>
        </label>
      </div>
      {fieldErrors.terms_accepted && <p className="field-error">{fieldErrors.terms_accepted}</p>}

      {globalError && (
        <div className="alert-error">{globalError}</div>
      )}

      <button
        type="submit"
        disabled={!form.terms_accepted || loading}
        className="btn-primary w-full"
      >
        {loading ? (
          <span className="flex items-center gap-2 justify-center">
            <svg className="animate-spin h-4 w-4" viewBox="0 0 24 24" fill="none">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"/>
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8z"/>
            </svg>
            Criando conta...
          </span>
        ) : (
          'Criar conta grátis'
        )}
      </button>
    </form>
  );
}
