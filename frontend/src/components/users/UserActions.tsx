'use client';

import { useState } from 'react';
import { User, updateUserStatus, removeUser, ApiError } from '@/services/users';

interface Props {
  user: User;
  onUpdated: (updated: User) => void;
  onRemoved: (id: string) => void;
  onClose: () => void;
}

export default function UserActions({ user, onUpdated, onRemoved, onClose }: Props) {
  const [confirmRemove, setConfirmRemove] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleToggleStatus() {
    setError('');
    setLoading(true);
    try {
      const newStatus = user.status === 'active' ? 'inactive' : 'active';
      const updated = await updateUserStatus(user.id, newStatus);
      onUpdated(updated);
      onClose();
    } catch (err) {
      const apiErr = err as ApiError;
      setError(apiErr.error ?? 'Erro ao atualizar status');
    } finally {
      setLoading(false);
    }
  }

  async function handleRemove() {
    setError('');
    setLoading(true);
    try {
      await removeUser(user.id);
      onRemoved(user.id);
      onClose();
    } catch (err) {
      const apiErr = err as ApiError;
      setError(apiErr.error ?? 'Erro ao remover usuário');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      style={{ background: 'rgba(30, 27, 75, 0.35)', backdropFilter: 'blur(4px)' }}
      onClick={onClose}
    >
      <div
        className="bg-white rounded-2xl shadow-xl w-full max-w-sm p-6 border border-gray-100"
        onClick={(e) => e.stopPropagation()}
      >
        {/* User info header */}
        <div className="flex items-center gap-3 mb-5">
          <div className="w-10 h-10 rounded-full bg-brand-100 text-brand-600 flex items-center
                          justify-center text-sm font-bold flex-shrink-0">
            {user.name.charAt(0).toUpperCase()}
          </div>
          <div>
            <p className="font-semibold text-gray-800">{user.name}</p>
            <p className="text-xs text-gray-400 font-mono">{user.whatsapp_phone}</p>
          </div>
        </div>

        {error && (
          <div className="alert-error mb-4">{error}</div>
        )}

        {!confirmRemove ? (
          <div className="space-y-2">
            <button
              onClick={handleToggleStatus}
              disabled={loading}
              className="btn-secondary w-full"
            >
              {user.status === 'active' ? '⏸ Desativar usuário' : '▶ Reativar usuário'}
            </button>
            <button
              onClick={() => setConfirmRemove(true)}
              className="btn-danger-outline w-full"
            >
              🗑 Remover usuário
            </button>
            <button onClick={onClose} className="btn-ghost w-full text-gray-400">
              Cancelar
            </button>
          </div>
        ) : (
          <div className="space-y-3">
            <div className="rounded-xl bg-red-50 border border-red-100 p-4">
              <p className="text-sm text-red-700 font-medium mb-1">Tem certeza?</p>
              <p className="text-sm text-red-600">
                Remover <strong>{user.name}</strong> é permanente e não pode ser desfeito.
              </p>
            </div>
            <button
              onClick={handleRemove}
              disabled={loading}
              className="btn-danger w-full"
            >
              {loading ? 'Removendo...' : 'Confirmar remoção'}
            </button>
            <button
              onClick={() => setConfirmRemove(false)}
              className="btn-ghost w-full text-gray-400"
            >
              Cancelar
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
