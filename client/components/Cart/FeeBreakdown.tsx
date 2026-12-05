import { rupees } from '@/lib/api';

type Fees = {
  total?: number; // cart: item total
  subtotal?: number; // order: item total
  bid_amount?: number;
  platform_fee: number;
  delivery: number;
  tax: number;
  discount: number;
  final?: number; // cart
};

export default function FeeBreakdown({ fee, grandTotal }: { fee: Fees; grandTotal?: number }) {
  const items = fee.subtotal ?? fee.total ?? 0;
  const total = grandTotal ?? fee.final ?? 0;
  const row = (label: string, value: string, cls = '') => (
    <div className={`flex justify-between text-sm ${cls}`}>
      <span>{label}</span>
      <span className="tabular-nums">{value}</span>
    </div>
  );

  return (
    <div className="space-y-1.5 text-gray-700">
      {fee.bid_amount != null ? (
        <>
          {row('Item total (catalogue)', rupees(items), 'line-through text-gray-400')}
          {row('Accepted bid', rupees(fee.bid_amount), 'text-green-700 font-medium')}
        </>
      ) : (
        row('Item total', rupees(items))
      )}
      {fee.discount > 0 && row('Discount', `− ${rupees(fee.discount)}`, 'text-green-700')}
      {row('Delivery', fee.delivery === 0 ? 'Free' : rupees(fee.delivery))}
      {row('Platform fee', rupees(fee.platform_fee))}
      {row('Tax', rupees(fee.tax))}
      <div className="border-t pt-2 mt-2">{row('To pay', rupees(total), 'font-semibold text-gray-900 text-base')}</div>
    </div>
  );
}
