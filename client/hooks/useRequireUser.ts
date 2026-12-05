'use client';
import { useEffect } from 'react';
import { usePathname, useRouter } from 'next/navigation';
import { useAppSelector } from '@/redux/store';
import type { UserType } from '@/types/User';

/** Sends logged out users to /login (and back here afterwards). */
export function useRequireUser(role?: UserType) {
  const router = useRouter();
  const pathname = usePathname();
  const { user, status } = useAppSelector((s) => s.auth);

  useEffect(() => {
    if (status !== 'ready') return;
    if (!user) router.replace(`/login?next=${encodeURIComponent(pathname)}`);
    else if (role && user.user_type !== role) router.replace('/');
  }, [user, status, role, router, pathname]);

  return status === 'ready' && user && (!role || user.user_type === role) ? user : null;
}
