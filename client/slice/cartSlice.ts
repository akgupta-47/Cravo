import { createAsyncThunk, createSlice } from '@reduxjs/toolkit';
import { catalog } from '@/lib/api';
import type { Cart } from '@/types/Product';

interface CartState {
  cart: Cart | null;
  pending: Record<string, boolean>; // product ids being updated
  error: string | null;
}

const initialState: CartState = { cart: null, pending: {}, error: null };

export const fetchCart = createAsyncThunk('cart/fetch', () => catalog<Cart>('/cart'));

export const setQuantity = createAsyncThunk(
  'cart/setQuantity',
  ({ productId, quantity }: { productId: string; quantity: number }) =>
    catalog<Cart>('/cart/items', { method: 'PUT', json: { product_id: productId, quantity } })
);

export const applyCoupon = createAsyncThunk('cart/coupon', (coupon: string) =>
  catalog<Cart>('/cart/coupon', { method: 'PUT', json: { coupon } })
);

const cartSlice = createSlice({
  name: 'cart',
  initialState,
  reducers: {
    clearLocalCart(state) {
      state.cart = null;
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase(fetchCart.fulfilled, (state, action) => {
        state.cart = action.payload;
      })
      .addCase(setQuantity.pending, (state, action) => {
        state.pending[action.meta.arg.productId] = true;
        state.error = null;
      })
      .addCase(setQuantity.fulfilled, (state, action) => {
        delete state.pending[action.meta.arg.productId];
        state.cart = action.payload;
      })
      .addCase(setQuantity.rejected, (state, action) => {
        delete state.pending[action.meta.arg.productId];
        state.error = action.error.message ?? 'Could not update cart';
      })
      .addCase(applyCoupon.fulfilled, (state, action) => {
        state.cart = action.payload;
        state.error = null;
      })
      .addCase(applyCoupon.rejected, (state, action) => {
        state.error = action.error.message ?? 'Invalid coupon';
      });
  },
});

export const { clearLocalCart } = cartSlice.actions;
export default cartSlice.reducer;
