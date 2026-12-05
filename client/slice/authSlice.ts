import { createAsyncThunk, createSlice } from '@reduxjs/toolkit';
import { ApiError, auth } from '@/lib/api';
import type { User } from '@/types/User';

interface AuthState {
  user: User | null;
  status: 'idle' | 'loading' | 'ready';
}

const initialState: AuthState = { user: null, status: 'idle' };

// The auth cookie is httpOnly, so the client asks the auth-server who it is.
export const fetchMe = createAsyncThunk('auth/me', async () => {
  try {
    return await auth<User>('/users/me');
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) return null;
    throw e;
  }
});

export const logout = createAsyncThunk('auth/logout', async () => {
  await auth('/users/logout', { method: 'POST' });
});

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setUser(state, action: { payload: User | null }) {
      state.user = action.payload;
      state.status = 'ready';
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase(fetchMe.pending, (state) => {
        state.status = 'loading';
      })
      .addCase(fetchMe.fulfilled, (state, action) => {
        state.user = action.payload;
        state.status = 'ready';
      })
      .addCase(fetchMe.rejected, (state) => {
        state.user = null;
        state.status = 'ready';
      })
      .addCase(logout.fulfilled, (state) => {
        state.user = null;
      });
  },
});

export const { setUser } = authSlice.actions;
export default authSlice.reducer;
