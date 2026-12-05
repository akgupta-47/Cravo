'use client';
import { useEffect } from 'react';
import { useAppDispatch, useAppSelector } from '@/redux/store';
import { fetchMe } from '@/slice/authSlice';
import { clearLocalCart, fetchCart } from '@/slice/cartSlice';

/** Loads the logged in user once, then their cart. */
export default function SessionLoader() {
  const dispatch = useAppDispatch();
  const { user, status } = useAppSelector((s) => s.auth);

  useEffect(() => {
    if (status === 'idle') dispatch(fetchMe());
  }, [status, dispatch]);

  useEffect(() => {
    if (user) dispatch(fetchCart());
    else dispatch(clearLocalCart());
  }, [user, dispatch]);

  return null;
}
