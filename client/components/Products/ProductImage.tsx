// Seed products have no photos, so show a coloured tile with an emoji per sub type.
const LOOK: Record<string, { emoji: string; bg: string }> = {
  DAIRY: { emoji: '🥛', bg: 'bg-sky-50' },
  BAKERY: { emoji: '🍞', bg: 'bg-amber-50' },
  SNACKS: { emoji: '🍿', bg: 'bg-orange-50' },
  FRUITS: { emoji: '🍎', bg: 'bg-rose-50' },
  VEGETABLES: { emoji: '🥬', bg: 'bg-green-50' },
  BEVERAGES: { emoji: '🧃', bg: 'bg-yellow-50' },
  PERSONAL_CARE: { emoji: '🧴', bg: 'bg-violet-50' },
  HOUSEHOLD: { emoji: '🧽', bg: 'bg-teal-50' },
  STATIONARY: { emoji: '✏️', bg: 'bg-indigo-50' },
  ELECTRICAL: { emoji: '💡', bg: 'bg-yellow-50' },
  ELECTRONICS: { emoji: '🔌', bg: 'bg-slate-100' },
  PLUMBING: { emoji: '🔧', bg: 'bg-blue-50' },
};

export function lookFor(subType?: string | null, category?: string | null) {
  return LOOK[subType ?? ''] ?? LOOK[category ?? ''] ?? { emoji: '🛒', bg: 'bg-gray-100' };
}

export default function ProductImage({
  image,
  name,
  subType,
  category,
  className = '',
  size = 'text-6xl',
}: {
  image?: string | null;
  name: string;
  subType?: string | null;
  category?: string | null;
  className?: string;
  size?: string;
}) {
  if (image) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={image} alt={name} className={`object-cover ${className}`} />;
  }
  const look = lookFor(subType, category);
  return (
    <div className={`flex items-center justify-center ${look.bg} ${className}`} aria-label={name}>
      <span className={size} aria-hidden>
        {look.emoji}
      </span>
    </div>
  );
}
