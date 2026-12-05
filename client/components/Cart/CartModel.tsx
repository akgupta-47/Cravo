'use client';
import { ChevronRight, ShoppingBag } from 'lucide-react';
import Link from 'next/link';
import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { rupees } from '@/lib/api';
import { useAppDispatch, useAppSelector } from '@/redux/store';
import { applyCoupon } from '@/slice/cartSlice';
import FeeBreakdown from './FeeBreakdown';
import QuantityControl from './QuantityControl';

export default function CartModal({ onClose }: { onClose: () => void }) {
  const [isVisible, setIsVisible] = useState(false);
  const [coupon, setCoupon] = useState('');
  const dispatch = useAppDispatch();
  const user = useAppSelector((s) => s.auth.user);
  const { cart, error } = useAppSelector((s) => s.cart);
  const items = cart?.items ?? [];

  useEffect(() => {
    // Trigger the slide-in animation when the modal is mounted
    setIsVisible(true);
    setCoupon(cart?.coupon ?? '');
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const close = () => {
    setIsVisible(false); // Trigger slide-out animation
    setTimeout(onClose, 300); // Wait for animation to finish before closing
  };

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-end z-50" onClick={close}>
      <div
        onClick={(e) => e.stopPropagation()}
        className={`bg-gray-50 shadow-lg h-full p-6 relative transform transition-transform duration-300 overflow-y-auto ${
          isVisible ? 'translate-x-0' : 'translate-x-full'
        } lg:w-[40%] md:w-[50%] sm:w-[80%] w-full`}
      >
        <div className="flex items-center mb-4">
          <button aria-label="Close cart" onClick={close}>
            <ChevronRight className="w-5 h-5 text-gray-600 mr-2" />
          </button>
          <h2 className="text-lg font-semibold text-gray-800">Your Shopping Cart</h2>
        </div>

        {!user && (
          <div className="bg-white rounded-lg p-6 text-center space-y-3">
            <p className="text-gray-700">Log in to start a cart.</p>
            <Button asChild className="bg-green-600 hover:bg-green-700">
              <Link href="/login">Log in</Link>
            </Button>
          </div>
        )}

        {user && items.length === 0 && (
          <div className="bg-white rounded-lg p-10 text-center text-gray-500 space-y-2">
            <ShoppingBag className="w-10 h-10 mx-auto text-gray-300" />
            <p>Your cart is empty.</p>
          </div>
        )}

        {user && items.length > 0 && cart && (
          <div className="space-y-4">
            <div className="bg-white shadow-sm rounded-lg p-4">
              <h3 className="text-base font-semibold text-gray-800 mb-2">Items ({items.length})</h3>
              <div className="divide-y">
                {items.map((item) => (
                  <div key={item.product_id} className="flex items-center gap-4 py-3">
                    <div className="flex-1 min-w-0">
                      <h4 className="text-sm font-semibold text-gray-800 truncate">{item.product_name}</h4>
                      <p className="text-sm text-gray-500">{rupees(item.price)} each</p>
                    </div>
                    <QuantityControl productId={item.product_id} />
                    <div className="w-16 text-right text-sm font-semibold text-gray-800">
                      {rupees(item.price * item.quantity)}
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div className="bg-white shadow-sm rounded-lg p-4 space-y-3">
              <form
                className="flex gap-2"
                onSubmit={(e) => {
                  e.preventDefault();
                  dispatch(applyCoupon(coupon));
                }}
              >
                <Input
                  value={coupon}
                  onChange={(e) => setCoupon(e.target.value)}
                  placeholder="Coupon (try CRAVO10)"
                  className="uppercase"
                />
                <Button type="submit" variant="outline">
                  Apply
                </Button>
              </form>
              {error && <p className="text-sm text-red-600">{error}</p>}
              <FeeBreakdown fee={cart.fee} />
            </div>

            <p className="text-xs text-gray-500 px-1">
              Shops near you will bid to fulfil this order. You pick the bid; the item total can only go down.
            </p>

            <Button asChild className="w-full h-12 bg-green-600 hover:bg-green-700 text-base">
              <Link href="/checkout" onClick={onClose}>
                Checkout · {rupees(cart.fee.final)}
              </Link>
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
