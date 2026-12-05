'use client';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { Suspense, useState } from 'react';
import AuthCard from '@/components/Auth/AuthCard';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AUTH_URL, auth } from '@/lib/api';
import { useAppDispatch } from '@/redux/store';
import { setUser } from '@/slice/authSlice';
import type { User } from '@/types/User';

function LoginForm() {
  const router = useRouter();
  const params = useSearchParams();
  const dispatch = useAppDispatch();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(params.get('error'));
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const user = await auth<User>('/users/login', { method: 'POST', json: { email, password } });
      dispatch(setUser(user));
      router.push(params.get('next') ?? (user.user_type === 'VENDOR' ? '/shop' : '/'));
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthCard
      title="Welcome back"
      subtitle={
        <>
          New here?{' '}
          <Link href="/signup" className="text-green-700 font-medium hover:underline">
            Create an account
          </Link>
        </>
      }
    >
      <form onSubmit={submit} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <Input id="email" type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="password">Password</Label>
          <Input
            id="password"
            type="password"
            autoComplete="current-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </div>
        {error && <p className="text-sm text-red-600">{error}</p>}
        <Button type="submit" disabled={busy} className="w-full bg-green-600 hover:bg-green-700">
          {busy ? 'Logging in…' : 'Log in'}
        </Button>
      </form>

      <div className="relative text-center text-xs text-gray-400">
        <span className="bg-white px-2 relative z-10">or</span>
        <div className="absolute inset-x-0 top-1/2 border-t" />
      </div>

      <Button asChild variant="outline" className="w-full">
        <a href={`${AUTH_URL}/auth/google/login`}>Continue with Google</a>
      </Button>
    </AuthCard>
  );
}

export default function LoginPage() {
  return (
    <Suspense>
      <LoginForm />
    </Suspense>
  );
}
