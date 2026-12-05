'use client';

import { Home, MapPin, Plus } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { auth } from '@/lib/api';
import { type Address, formatAddress } from '@/types/User';
import AddressForm from './AddressForm';

export default function Addresses() {
  const [addresses, setAddresses] = useState<Address[] | null>(null);
  const [adding, setAdding] = useState(false);

  useEffect(() => {
    auth<Address[]>('/api/v1/profile/me')
      .then(setAddresses)
      .catch(() => setAddresses([]));
  }, []);

  return (
    <>
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-gray-800">Addresses</h2>
        {!adding && (
          <Button variant="outline" onClick={() => setAdding(true)}>
            <Plus className="w-4 h-4 mr-1" /> Add new
          </Button>
        )}
      </div>

      {adding && (
        <div className="rounded-lg border p-4">
          <AddressForm
            onSaved={(a) => {
              setAddresses((l) => [...(l ?? []), a]);
              setAdding(false);
            }}
            onCancel={() => setAdding(false)}
          />
        </div>
      )}

      {addresses?.length === 0 && !adding && <p className="text-gray-500">No saved addresses yet.</p>}

      <div className="space-y-3 overflow-y-auto">
        {addresses?.map((a) => (
          <div key={a.id} className="flex gap-3 rounded-lg bg-gray-50 p-4">
            {a.label === 'Home' ? <Home className="w-5 h-5 text-green-600" /> : <MapPin className="w-5 h-5 text-green-600" />}
            <div>
              <p className="font-medium text-gray-900">
                {a.label} {a.name && <span className="font-normal text-gray-500">· {a.name}</span>}
              </p>
              <p className="text-sm text-gray-600">{formatAddress(a)}</p>
              {a.phone_number && <p className="text-sm text-gray-500">{a.phone_number}</p>}
            </div>
          </div>
        ))}
      </div>
    </>
  );
}
