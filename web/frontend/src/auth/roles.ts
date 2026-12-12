import type { AdminRole, User } from '../api'
import type { TranslationKey } from '../i18n/types'

// The UI only hides what a user can't use; the backend re-checks every call.

export function isAuthor(user: User | null): boolean {
  return !!user?.isAuthor
}

// manager is a superset of reviewer
export function canReview(user: User | null): boolean {
  return user?.adminRole === 'reviewer' || user?.adminRole === 'manager'
}

export function canManage(user: User | null): boolean {
  return user?.adminRole === 'manager'
}

export const adminRoles: AdminRole[] = ['none', 'reviewer', 'manager']

// dictionary key of an admin role's name
export function adminRoleKey(role: AdminRole): TranslationKey {
  switch (role) {
    case 'reviewer':
      return 'roles.reviewer'
    case 'manager':
      return 'roles.manager'
    default:
      return 'roles.none'
  }
}
