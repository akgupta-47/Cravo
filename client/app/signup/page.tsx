'use client';
import { ShoppingBasket, Store } from 'lucide-react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useState } from 'react';
import AuthCard from '@/components/Auth/AuthCard';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { auth } from '@/lib/api';
import { useAppDispatch } from '@/redux/store';
import { setUser } from '@/slice/authSlice';
import type { User, UserType } from '@/types/User';

const ROLES: { value: UserType; title: string; body: string; icon: React.ReactNode }[] = [
  { value: 'USER', title: 'I want to shop', body: 'Order and pick the best bid', icon: <ShoppingBasket className="w-5 h-5" /> },
  { value: 'VENDOR', title: 'I run a shop', body: 'See nearby orders and bid', icon: <Store className="w-5 h-5" /> },
];

export default function SignupPage() {
  const router = useRouter();
  const dispatch = useAppDispatch();
  const [form, setForm] = useState({
    first_name: '',
    last_name: '',
    email: '',
    phone: '',
    password: '',
    user_type: 'USER' as UserType,
  });
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const user = await auth<User>('/users/signup', { method: 'POST', json: form });
      dispatch(setUser(user));
      router.push(user.user_type === 'VENDOR' ? '/shop' : '/');
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthCard
      title="Create your account"
      subtitle={
        <>
          Already have one?{' '}
          <Link href="/login" className="text-green-700 font-medium hover:underline">
            Log in
          </Link>
        </>
      }
    >
      <form onSubmit={submit} className="space-y-4">
        <div className="grid grid-cols-2 gap-3">
          {ROLES.map((r) => (
            <button
              type="button"
              key={r.value}
              onClick={() => setForm((f) => ({ ...f, user_type: r.value }))}
              className={`rounded-lg border p-3 text-left transition ${
                form.user_type === r.value ? 'border-green-600 bg-green-50 ring-1 ring-green-600' : 'hover:bg-gray-50'
              }`}
            >
              <div className="flex items-center gap-2 font-medium text-gray-900">
                {r.icon} {r.title}
              </div>
              <p className="text-xs text-gray-500 mt-1">{r.body}</p>
            </button>
          ))}
        </div>

        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-2">
            <Label htmlFor="first_name">{form.user_type === 'VENDOR' ? 'Shop name' : 'First name'}</Label>
            <Input id="first_name" required minLength={2} value={form.first_name} onChange={set('first_name')} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="last_name">{form.user_type === 'VENDOR' ? 'Area' : 'Last name'}</Label>
            <Input id="last_name" required minLength={2} value={form.last_name} onChange={set('last_name')} />
          </div>
        </div>
        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <Input id="email" type="email" autoComplete="email" required value={form.email} onChange={set('email')} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="phone">Phone</Label>
          <Input id="phone" type="tel" required value={form.phone} onChange={set('phone')} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="password">Password</Label>
          <Input
            id="password"
            type="password"
            autoComplete="new-password"
            required
            minLength={6}
            value={form.password}
            onChange={set('password')}
          />
        </div>
        {error && <p className="text-sm text-red-600">{error}</p>}
        <Button type="submit" disabled={busy} className="w-full bg-green-600 hover:bg-green-700">
          {busy ? 'Creating account…' : 'Create account'}
        </Button>
      </form>
    </AuthCard>
  );
}
