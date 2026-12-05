'use client';
import { Minus, Plus } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { Button } from '@/components/ui/button';
import { useAppDispatch, useAppSelector } from '@/redux/store';
import { setQuantity } from '@/slice/cartSlice';

/** "Add" button that turns into a - n + stepper once the product is in the cart. */
export default function QuantityControl({ productId, compact = false }: { productId: string; compact?: boolean }) {
  const dispatch = useAppDispatch();
  const router = useRouter();
  const user = useAppSelector((s) => s.auth.user);
  const quantity = useAppSelector(
    (s) => s.cart.cart?.items.find((i) => i.product_id === productId)?.quantity ?? 0
  );
  const busy = useAppSelector((s) => !!s.cart.pending[productId]);

  const change = (q: number) => {
    if (!user) {
      router.push('/login?next=/');
      return;
    }
    dispatch(setQuantity({ productId, quantity: q }));
  };

  if (quantity === 0) {
    return (
      <Button
        size={compact ? 'sm' : 'default'}
        disabled={busy}
        onClick={() => change(1)}
        className="bg-green-600 hover:bg-green-700 text-white"
      >
        Add
      </Button>
    );
  }

  return (
    <div className="flex items-center rounded-md bg-green-600 text-white">
      <button
        aria-label="Remove one"
        disabled={busy}
        onClick={() => change(quantity - 1)}
        className="px-2 py-1.5 hover:bg-green-700 rounded-l-md disabled:opacity-60"
      >
        <Minus className="w-4 h-4" />
      </button>
      <span className="w-7 text-center text-sm font-semibold tabular-nums">{quantity}</span>
      <button
        aria-label="Add one"
        disabled={busy}
        onClick={() => change(quantity + 1)}
        className="px-2 py-1.5 hover:bg-green-700 rounded-r-md disabled:opacity-60"
      >
        <Plus className="w-4 h-4" />
      </button>
    </div>
  );
}
