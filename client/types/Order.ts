// Shapes returned by the Go order service (golang/model)
export type OrderStatus = 'BIDDING' | 'ACCEPTED' | 'PAID' | 'CANCELLED';

export interface OrderItem {
  product_id: string;
  product_name: string;
  price: number;
  quantity: number;
  available: boolean;
}

export interface Order {
  id: string;
  user_id: string;
  status: OrderStatus;
  shop_id?: string;
  shop_name?: string;
  profile_id?: string;
  address: string;
  subtotal: number;
  platform_fee: number;
  delivery: number;
  tax: number;
  discount: number;
  total: number;
  bid_id?: string;
  bid_amount?: number;
  eta_minutes?: number;
  payment_mode?: string;
  created_at: string;
  updated_at: string;
  items: OrderItem[];
}

export interface Bid {
  id: string;
  order_id: string;
  shop_id: string;
  shop_name: string;
  amount: number;
  eta_minutes: number;
  distance: number;
  status: 'OPEN' | 'ACCEPTED' | 'REJECTED';
  created_at: string;
}

// What the order websockets send (golang/utils/appUtils/bidService.go Event)
export interface OrderEvent {
  type: 'order.open' | 'order.closed' | 'bid' | 'status' | 'error';
  order?: Order;
  bid?: Bid;
  error?: string;
}

// Delivery tracking from the catalog service (fastapi/controllers/TrackRouter.py)
export type TrackStatus = 'placed' | 'accepted' | 'on_the_way' | 'reached' | 'delivered' | 'failed';

export interface Track {
  id: string;
  order_id: string;
  user_id: string;
  shop_id: string;
  status: TrackStatus;
  rider?: string | null;
  etam: number;
}
