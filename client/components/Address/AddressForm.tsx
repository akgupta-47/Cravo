'use client';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { auth } from '@/lib/api';
import type { Address } from '@/types/User';

const LABELS = ['Home', 'Work', 'Other'];

/** Saves a delivery address as an auth-server profile. */
export default function AddressForm({ onSaved, onCancel }: { onSaved: (a: Address) => void; onCancel?: () => void }) {
  const [a, setA] = useState({
    label: 'Home',
    name: '',
    house_number: '',
    street: '',
    area: '',
    city: '',
    pincode: '',
    phone_number: '',
  });
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof a) => (e: React.ChangeEvent<HTMLInputElement>) => setA((v) => ({ ...v, [k]: e.target.value }));

  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      onSaved(await auth<Address>('/api/v1/profile/new', { method: 'POST', json: { ...a, country: 'India' } }));
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const field = (k: keyof typeof a, label: string, required = true, cls = '') => (
    <div className={`space-y-1 ${cls}`}>
      <Label htmlFor={k}>{label}</Label>
      <Input id={k} required={required} value={a[k]} onChange={set(k)} />
    </div>
  );

  return (
    <form onSubmit={save} className="space-y-3">
      <div className="flex gap-2">
        {LABELS.map((l) => (
          <button
            type="button"
            key={l}
            onClick={() => setA((v) => ({ ...v, label: l }))}
            className={`px-3 py-1 rounded-full text-sm border ${a.label === l ? 'bg-green-600 text-white border-green-600' : 'bg-white'}`}
          >
            {l}
          </button>
        ))}
      </div>
      <div className="grid grid-cols-2 gap-3">
        {field('name', 'Receiver name')}
        {field('phone_number', 'Phone')}
        {field('house_number', 'Flat / house no.')}
        {field('street', 'Building / street')}
        {field('area', 'Area')}
        {field('city', 'City')}
        {field('pincode', 'Pincode')}
      </div>
      {error && <p className="text-sm text-red-600">{error}</p>}
      <div className="flex gap-2">
        <Button type="submit" disabled={busy} className="bg-green-600 hover:bg-green-700">
          {busy ? 'Saving…' : 'Save address'}
        </Button>
        {onCancel && (
          <Button type="button" variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
        )}
      </div>
    </form>
  );
}
