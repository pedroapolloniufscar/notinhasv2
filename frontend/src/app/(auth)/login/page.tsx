'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { login, ApiError } from '@/services/auth';
import Logo from '@/components/ui/Logo';

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const resp = await login({ email, password });
      sessionStorage.setItem('token', resp.token);
      router.push('/dashboard');
    } catch (err) {
      const apiErr = err as ApiError;
      setError(apiErr.error ?? 'Credenciais inválidas');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen flex items-center justify-center px-4 py-12"
          style={{ background: 'linear-gradient(135deg, #EEF2FF 0%, #F8F7FF 60%, #ECFDF5 100%)' }}>
      <div className="w-full max-w-sm">
        {/* Logo centered above card */}
        <div className="flex justify-center mb-8">
          <Logo size={40} />
        </div>

        <div className="card-md">
          <div className="mb-6 text-center">
            <h1 className="text-2xl font-bold text-brand-900 tracking-tight">Bem-vindo de volta</h1>
            <p className="text-sm text-gray-500 mt-1">Entre na sua conta para continuar</p>
          </div>

          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="label">E-mail</label>
              <input
                type="email"
                className="input-field"
                placeholder="voce@empresa.com.br"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </div>

            <div>
              <label className="label">Senha</label>
              <input
                type="password"
                className="input-field"
                placeholder="••••••••"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
              />
            </div>

            {error && <p className="alert-error">{error}</p>}

            <button type="submit" disabled={loading} className="btn-primary w-full mt-2">
              {loading ? 'Entrando...' : 'Entrar'}
            </button>
          </form>
        </div>

        <p className="mt-5 text-center text-sm text-gray-500">
          Não tem conta?{' '}
          <a href="/register" className="font-semibold text-brand-600 hover:text-brand-700">
            Criar conta grátis
          </a>
        </p>
      </div>
    </main>
  );
}
