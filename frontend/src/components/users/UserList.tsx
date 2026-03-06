'use client';

import { User } from '@/services/users';

interface Props {
  users: User[];
  onAction: (user: User) => void;
}

function RoleLabel({ role }: { role: string }) {
  return (
    <span className={`badge ${role === 'admin' ? 'bg-brand-100 text-brand-700' : 'bg-gray-100 text-gray-500'}`}>
      {role === 'admin' ? 'Admin' : 'Colaborador'}
    </span>
  );
}

function StatusDot({ status }: { status: string }) {
  return (
    <span className={`badge ${status === 'active' ? 'badge-active' : 'badge-inactive'}`}>
      <span className={`inline-block w-1.5 h-1.5 rounded-full mr-1.5 ${
        status === 'active' ? 'bg-accent-500' : 'bg-gray-400'
      }`} />
      {status === 'active' ? 'Ativo' : 'Inativo'}
    </span>
  );
}

export default function UserList({ users, onAction }: Props) {
  if (users.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-12 text-center">
        <div className="w-12 h-12 rounded-2xl bg-brand-50 flex items-center justify-center text-brand-400 mb-3">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
            <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/>
            <circle cx="9" cy="7" r="4"/>
            <path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>
          </svg>
        </div>
        <p className="text-sm font-medium text-gray-500">Nenhum usuário encontrado</p>
        <p className="text-xs text-gray-400 mt-1">Adicione um colaborador acima</p>
      </div>
    );
  }

  return (
    <div className="overflow-x-auto">
      <table className="min-w-full">
        <thead>
          <tr className="border-b border-gray-100">
            <th className="px-5 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
              Nome
            </th>
            <th className="px-5 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider hidden sm:table-cell">
              WhatsApp
            </th>
            <th className="px-5 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
              Função
            </th>
            <th className="px-5 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
              Status
            </th>
            <th className="px-5 py-3" />
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-50">
          {users.map((user) => (
            <tr key={user.id} className="hover:bg-gray-50/50 transition-colors">
              <td className="px-5 py-4">
                <div className="flex items-center gap-3">
                  {/* Avatar initials */}
                  <div className="w-8 h-8 rounded-full bg-brand-100 text-brand-600 flex items-center
                                  justify-center text-xs font-bold flex-shrink-0">
                    {user.name.charAt(0).toUpperCase()}
                  </div>
                  <span className="text-sm font-medium text-gray-800">{user.name}</span>
                </div>
              </td>
              <td className="px-5 py-4 hidden sm:table-cell">
                <span className="text-sm text-gray-500 font-mono">{user.whatsapp_phone}</span>
              </td>
              <td className="px-5 py-4">
                <RoleLabel role={user.role} />
              </td>
              <td className="px-5 py-4">
                <StatusDot status={user.status} />
              </td>
              <td className="px-5 py-4 text-right">
                <button
                  onClick={() => onAction(user)}
                  className="text-xs font-medium text-brand-600 hover:text-brand-700
                             hover:bg-brand-50 px-2.5 py-1.5 rounded-lg transition-colors"
                >
                  Ações
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
