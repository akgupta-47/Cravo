'use client';
import { ShoppingCart, Store, User } from 'lucide-react';
import Link from 'next/link';
import { Suspense, useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { useAppSelector } from '@/redux/store';
import CartModal from '../Cart/CartModel';
import LocationSelect from './LocationSelect';
import SearchBar from './SearchBar';

export default function Header({ showSearch = true }: { showSearch?: boolean }) {
  const [isCartModalOpen, setIsCartModalOpen] = useState(false);
  const user = useAppSelector((s) => s.auth.user);
  const count = useAppSelector((s) => s.cart.cart?.items.reduce((n, i) => n + i.quantity, 0) ?? 0);
  const isShop = user?.user_type === 'VENDOR';

  return (
    <>
      <header className="bg-white shadow-sm border-b sticky top-0 z-40">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center w-full h-16 gap-4">
            <Link href="/" className="hidden sm:flex items-center space-x-3">
              <div className="w-10 h-10 bg-green-600 rounded-xl flex items-center justify-center">
                <ShoppingCart className="w-6 h-6 text-white" />
              </div>
              <span className="text-xl font-bold text-green-600">Cravo</span>
            </Link>

            <LocationSelect />

            {showSearch && (
              <div className="hidden lg:flex w-80 mx-auto">
                <Suspense>
                  <SearchBar />
                </Suspense>
              </div>
            )}

            <div className="flex items-center ml-auto space-x-4">
              {isShop && (
                <Link
                  href="/shop"
                  className="flex items-center gap-1 text-sm font-medium text-green-700 hover:text-green-800"
                >
                  <Store className="w-5 h-5" /> <span className="hidden sm:inline">Shop dashboard</span>
                </Link>
              )}

              {!isShop && (
                <button
                  aria-label="Open cart"
                  className="relative"
                  onClick={() => setIsCartModalOpen(true)}
                >
                  <ShoppingCart className="w-6 h-6 text-gray-600" />
                  {count > 0 && (
                    <Badge className="absolute -top-2 -right-2 w-5 h-5 rounded-full bg-red-500 text-white text-xs flex items-center justify-center p-0">
                      {count}
                    </Badge>
                  )}
                </button>
              )}

              {user ? (
                <Link
                  href="/account"
                  title={`${user.first_name} ${user.last_name}`}
                  className="w-8 h-8 bg-green-600 rounded-full flex items-center justify-center text-white text-sm font-semibold"
                >
                  {user.first_name?.[0]?.toUpperCase() ?? <User className="w-5 h-5" />}
                </Link>
              ) : (
                <Link href="/login" className="text-sm font-medium text-green-700 hover:text-green-800">
                  Log in
                </Link>
              )}
            </div>
          </div>

          {showSearch && (
            <div className="mt-2 mb-4 lg:hidden">
              <Suspense>
                <SearchBar />
              </Suspense>
            </div>
          )}
        </div>
      </header>

      {isCartModalOpen && <CartModal onClose={() => setIsCartModalOpen(false)} />}
    </>
  );
}
