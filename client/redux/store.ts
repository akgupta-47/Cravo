import { configureStore } from '@reduxjs/toolkit';
import { useDispatch, useSelector } from 'react-redux';
import accountSidebarSlice from '../slice/accountSidebarSlice';
import authSlice from '../slice/authSlice';
import cartSlice from '../slice/cartSlice';

const store = configureStore({
  reducer: {
    accountSidebar: accountSidebarSlice,
    auth: authSlice,
    cart: cartSlice,
  },
});

// Infer the `RootState` type from the store itself
export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;

export const useAppDispatch = useDispatch.withTypes<AppDispatch>();
export const useAppSelector = useSelector.withTypes<RootState>();

export default store;
