"use client";
import { setSelectedSection } from '@/slice/accountSidebarSlice';
import {
  CreditCard,
  HelpCircle,
  Home,
  LogOut,
  ShoppingBag,
  User,
} from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useAppDispatch, useAppSelector } from '@/redux/store';
import { logout } from '@/slice/authSlice';

export default function AccountSidebar() {
  const dispatch = useAppDispatch();
  const router = useRouter();
  const user = useAppSelector((s) => s.auth.user);

  const handleSectionChange = (section: string) => {
    dispatch(setSelectedSection(section));
  };

  return (
    <>
      <div className="p-6">
        <div className="flex items-center space-x-6">
          {/* User Photo */}
          <div className="w-20 h-20 bg-green-600 rounded-full flex items-center justify-center text-3xl font-semibold text-white">
            {user?.first_name?.[0]?.toUpperCase()}
          </div>

          {/* User Details */}
          <div>
            <h3 className="text-lg font-semibold text-gray-800">
              {user?.first_name} {user?.last_name}
            </h3>
            <p className="text-sm text-gray-600">{user?.email}</p>
            <p className="text-sm text-gray-600">{user?.phone}</p>
          </div>
        </div>
      </div>

      <div className="flex-2 flex flex-col space-y-4 py-4">
        {/* Sidebar Buttons */}
        <button
          className="hover:bg-gray-200 text-black px-8 py-4 w-full text-left"
          onClick={() => handleSectionChange('orders')}
        >
          <ShoppingBag className="inline mr-2" />
          Orders
        </button>
        <button
          className="hover:bg-gray-200 text-black px-8 py-4 w-full text-left"
          onClick={() => handleSectionChange('addresses')}
        >
          <Home className="inline mr-2" />
          Addresses
        </button>
        <button
          className="hover:bg-gray-200 text-black px-8 py-4 w-full text-left"
          onClick={() => handleSectionChange('profile')}
        >
          <User className="inline mr-2" />
          Profile
        </button>
        <button
          className="hover:bg-gray-200 text-black px-8 py-4 w-full text-left"
          onClick={() => handleSectionChange('payment')}
        >
          <CreditCard className="inline mr-2" />
          Payment
        </button>
        <button
          className="hover:bg-gray-200 text-black px-8 py-4 w-full text-left"
          onClick={() => handleSectionChange('help')}
        >
          <HelpCircle className="inline mr-2" />
          Help
        </button>
        <button
          className="hover:bg-gray-200 text-black px-8 py-4 w-full text-left"
          onClick={async () => {
            await dispatch(logout());
            router.push('/');
          }}
        >
          <LogOut className="inline mr-2" />
          Logout
        </button>
      </div>
    </>
  );
}
