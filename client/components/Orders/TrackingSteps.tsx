import { Check } from 'lucide-react';
import type { TrackStatus } from '@/types/Order';

export const TRACK_STEPS: { status: TrackStatus; label: string }[] = [
  { status: 'placed', label: 'Paid, waiting for shop' },
  { status: 'accepted', label: 'Shop is packing' },
  { status: 'on_the_way', label: 'On the way' },
  { status: 'reached', label: 'Arrived' },
  { status: 'delivered', label: 'Delivered' },
];

export default function TrackingSteps({ status }: { status: TrackStatus }) {
  if (status === 'failed') {
    return <p className="text-red-600 font-medium">Delivery failed. The shop will contact you.</p>;
  }
  const current = TRACK_STEPS.findIndex((s) => s.status === status);
  return (
    <ol className="space-y-3">
      {TRACK_STEPS.map((s, i) => {
        const done = i <= current;
        return (
          <li key={s.status} className="flex items-center gap-3">
            <span
              className={`w-6 h-6 rounded-full flex items-center justify-center text-xs ${
                done ? 'bg-green-600 text-white' : 'bg-gray-200 text-gray-500'
              } ${i === current ? 'ring-4 ring-green-100' : ''}`}
            >
              {done ? <Check className="w-4 h-4" /> : i + 1}
            </span>
            <span className={done ? 'text-gray-900 font-medium' : 'text-gray-400'}>{s.label}</span>
          </li>
        );
      })}
    </ol>
  );
}
