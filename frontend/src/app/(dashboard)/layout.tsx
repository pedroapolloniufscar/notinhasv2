'use client';

import { useEffect } from 'react';
import { useRouter, usePathname } from 'next/navigation';
import Logo from '@/components/ui/Logo';

const navLinks = [
  { href: '/dashboard', label: 'Início' },
  { href: '/dashboard/users', label: 'Usuários' },
];

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    const token = sessionStorage.getItem('token');
    if (!token) router.replace('/login');
  }, [router]);

  return (
    <div className="min-h-screen" style={{ background: 'var(--surface-soft)' }}>
      {/* Header */}
      <header className="bg-white border-b border-gray-100 sticky top-0 z-30 shadow-sm">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between">
          {/* Logo */}
          <a href="/dashboard" className="flex-shrink-0">
            <Logo size={32} />
          </a>

          {/* Nav */}
          <nav className="flex items-center gap-1">
            {navLinks.map((link) => {
              const active = pathname === link.href;
              return (
                <a
                  key={link.href}
                  href={link.href}
                  className={`px-3 py-1.5 rounded-lg text-sm font-medium transition-colors ${
                    active
                      ? 'bg-brand-50 text-brand-600'
                      : 'text-gray-500 hover:bg-gray-100 hover:text-gray-800'
                  }`}
                >
                  {link.label}
                </a>
              );
            })}

            <div className="w-px h-5 bg-gray-200 mx-2" />

            <button
              onClick={() => {
                sessionStorage.removeItem('token');
                window.location.href = '/login';
              }}
              className="px-3 py-1.5 rounded-lg text-sm font-medium text-gray-500
                         hover:bg-red-50 hover:text-red-600 transition-colors"
            >
              Sair
            </button>
          </nav>
        </div>
      </header>

      {/* Page content */}
      <main className="max-w-5xl mx-auto px-4 sm:px-6 py-8">{children}</main>
    </div>
  );
}
