export type UserType = 'USER' | 'VENDOR' | 'RIDER' | 'ADMIN';

// GET /users/me on the auth-server
export interface User {
  user_id: string;
  email: string;
  first_name: string;
  last_name: string;
  phone?: string;
  user_type: UserType;
}

// auth-server Profile = a saved delivery address
export interface Address {
  id: string;
  label: string;
  name?: string;
  house_number?: string;
  street?: string;
  landmark?: string;
  area?: string;
  city?: string;
  state?: string;
  pincode?: string;
  phone_number?: string;
  is_default?: boolean;
  latitude?: number;
  longitude?: number;
}

export const formatAddress = (a: Address) =>
  [a.house_number, a.street, a.landmark, a.area, a.city, a.state, a.pincode].filter(Boolean).join(', ');
