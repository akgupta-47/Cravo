// Shape returned by the catalog service (fastapi/data/ProductSchema.py ProductESearch)
export interface Product {
  id: string;
  name: string;
  description?: string | null;
  category?: string | null;
  sub_type?: string | null;
  price: number;
  unit?: number | null;
  weight?: number | null;
  image?: string | null;
  status?: string | null;
}

export interface CartItem {
  product_id: string;
  product_name: string;
  quantity: number;
  price: number;
}

export interface Fee {
  total: number;
  platform_fee: number;
  surge: number;
  delivery: number;
  tax: number;
  discount: number;
  final: number;
}

export interface Cart {
  user_id: string;
  items: CartItem[];
  fee: Fee;
  coupon: string;
}
