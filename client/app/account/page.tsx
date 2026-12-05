'use client';
import Header from '@/components/NavHeader/Header';
import Account from '@/components/Account/Account';
import { useRequireUser } from '@/hooks/useRequireUser';

export default function Page() {
  const user = useRequireUser();
  return (
    <div className="min-h-screen bg-gray-50">
      <Header showSearch={false} />
      <main className="py-8">{user && <Account />}</main>
    </div>
  );
}
