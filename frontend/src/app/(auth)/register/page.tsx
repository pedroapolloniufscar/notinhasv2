'use client';

import { useRouter } from 'next/navigation';
import RegisterForm from '@/components/auth/RegisterForm';
import Logo from '@/components/ui/Logo';

export default function RegisterPage() {
  const router = useRouter();

  return (
    <main className="min-h-screen flex items-center justify-center px-4 py-12"
          style={{ background: 'linear-gradient(135deg, #EEF2FF 0%, #F8F7FF 60%, #ECFDF5 100%)' }}>
      <div className="w-full max-w-lg">
        {/* Logo centered above card */}
        <div className="flex flex-col items-center mb-8 gap-2">
          <Logo size={40} />
          <p className="text-sm text-gray-500 font-medium">Reembolsos sem burocracia</p>
        </div>

        <div className="card-md">
          <div className="mb-6">
            <h1 className="text-2xl font-bold text-brand-900 tracking-tight">Criar conta grátis</h1>
            <p className="text-sm text-gray-500 mt-1">Configure sua empresa em menos de 3 minutos</p>
          </div>

          <RegisterForm onSuccess={() => router.push('/dashboard')} />
        </div>

        <p className="mt-5 text-center text-sm text-gray-500">
          Já tem conta?{' '}
          <a href="/login" className="font-semibold text-brand-600 hover:text-brand-700">
            Entrar
          </a>
        </p>
      </div>
    </main>
  );
}
