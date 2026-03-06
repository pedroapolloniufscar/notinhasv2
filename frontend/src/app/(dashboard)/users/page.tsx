'use client';

import { useEffect, useState } from 'react';
import { listUsers, User } from '@/services/users';
import UserList from '@/components/users/UserList';
import AddUserForm from '@/components/users/AddUserForm';
import UserActions from '@/components/users/UserActions';

export default function UsersPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [selectedUser, setSelectedUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => { loadUsers(); }, []);

  async function loadUsers() {
    setLoading(true);
    try {
      const data = await listUsers();
      setUsers(data);
    } catch {
      setError('Erro ao carregar usuários.');
    } finally {
      setLoading(false);
    }
  }

  function handleUserAdded(user: User) {
    setUsers((prev) => [user, ...prev]);
  }

  function handleUpdated(updated: User) {
    setUsers((prev) => prev.map((u) => (u.id === updated.id ? updated : u)));
  }

  function handleRemoved(id: string) {
    setUsers((prev) => prev.filter((u) => u.id !== id));
  }

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <h1 className="page-title">Usuários</h1>
        <span className="badge bg-brand-100 text-brand-600">
          {users.length} {users.length === 1 ? 'usuário' : 'usuários'}
        </span>
      </div>

      {/* Add user */}
      <div className="card">
        <AddUserForm onUserAdded={handleUserAdded} />
      </div>

      {/* User list */}
      <div className="card !p-0 overflow-hidden">
        {loading ? (
          <div className="flex items-center justify-center py-12 text-gray-400 text-sm gap-2">
            <svg className="animate-spin h-4 w-4" viewBox="0 0 24 24" fill="none">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"/>
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8z"/>
            </svg>
            Carregando...
          </div>
        ) : error ? (
          <p className="alert-error m-4">{error}</p>
        ) : (
          <UserList users={users} onAction={(user) => setSelectedUser(user)} />
        )}
      </div>

      {selectedUser && (
        <UserActions
          user={selectedUser}
          onUpdated={handleUpdated}
          onRemoved={handleRemoved}
          onClose={() => setSelectedUser(null)}
        />
      )}
    </div>
  );
}
