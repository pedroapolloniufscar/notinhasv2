export default function DashboardPage() {
  return (
    <div className="space-y-6">
      {/* Hero card */}
      <div
        className="rounded-2xl p-8 text-white relative overflow-hidden"
        style={{
          background: 'linear-gradient(135deg, #6366F1 0%, #4F46E5 50%, #4338CA 100%)',
        }}
      >
        {/* Decorative circles */}
        <div className="absolute -top-10 -right-10 w-48 h-48 rounded-full bg-white/5" />
        <div className="absolute -bottom-8 -right-4 w-32 h-32 rounded-full bg-white/5" />

        <div className="relative">
          <div className="inline-flex items-center gap-2 bg-white/15 backdrop-blur-sm
                          rounded-full px-3 py-1 text-xs font-medium mb-4">
            <span className="inline-block w-1.5 h-1.5 rounded-full bg-accent-400" />
            Fase 1 — MVP ativo
          </div>
          <h1 className="text-2xl font-bold tracking-tight mb-1">
            Bem-vindo ao notinhas
          </h1>
          <p className="text-indigo-200 text-sm max-w-md">
            Reembolsos de despesas corporativas pelo WhatsApp, sem burocracia.
            Configure seus colaboradores e comece a usar hoje.
          </p>
        </div>
      </div>

      {/* Quick actions */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <a
          href="/dashboard/users"
          className="card hover:shadow-card-md transition-shadow group"
        >
          <div className="flex items-start gap-4">
            <div className="w-10 h-10 rounded-xl bg-brand-100 flex items-center justify-center
                            text-brand-600 group-hover:bg-brand-500 group-hover:text-white transition-colors">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/>
                <circle cx="9" cy="7" r="4"/>
                <path d="M23 21v-2a4 4 0 0 0-3-3.87"/>
                <path d="M16 3.13a4 4 0 0 1 0 7.75"/>
              </svg>
            </div>
            <div>
              <h3 className="font-semibold text-gray-800">Usuários</h3>
              <p className="text-sm text-gray-500 mt-0.5">
                Convide colaboradores e gerencie acessos
              </p>
            </div>
          </div>
        </a>

        <div className="card opacity-60 cursor-not-allowed">
          <div className="flex items-start gap-4">
            <div className="w-10 h-10 rounded-xl bg-gray-100 flex items-center justify-center text-gray-400">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <rect x="2" y="5" width="20" height="14" rx="2"/>
                <path d="M2 10h20"/>
              </svg>
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h3 className="font-semibold text-gray-500">Reembolsos</h3>
                <span className="badge bg-gray-100 text-gray-400 text-[10px]">Em breve</span>
              </div>
              <p className="text-sm text-gray-400 mt-0.5">
                Aprovação e processamento de despesas
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
