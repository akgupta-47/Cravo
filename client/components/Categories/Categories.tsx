'use client';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';

// Values match the catalog service's SubCategory enum.
const categories = [
  { name: 'All', sub: '', icon: '⏰' },
  { name: 'Dairy', sub: 'DAIRY', icon: '🥛' },
  { name: 'Bakery', sub: 'BAKERY', icon: '🍞' },
  { name: 'Snacks', sub: 'SNACKS', icon: '🍿' },
  { name: 'Fruits', sub: 'FRUITS', icon: '🍎' },
  { name: 'Vegetables', sub: 'VEGETABLES', icon: '🥬' },
  { name: 'Beverages', sub: 'BEVERAGES', icon: '🧃' },
  { name: 'Personal care', sub: 'PERSONAL_CARE', icon: '🧴' },
  { name: 'Household', sub: 'HOUSEHOLD', icon: '🧽' },
  { name: 'More', sub: 'BASIC', icon: '🛠️' },
];

export default function Categories() {
  const params = useSearchParams();
  const active = params.get('q') ? null : params.get('sub') ?? '';

  return (
    <div className="bg-white border-b">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-5 lg:grid-cols-10 gap-4 py-4">
          {categories.map((category) => {
            const isActive = active === category.sub;
            return (
              <Link
                key={category.name}
                href={category.sub ? `/?sub=${category.sub}` : '/'}
                className={`flex flex-col items-center space-y-2 min-w-0 cursor-pointer group ${
                  isActive ? 'text-green-700' : 'text-gray-600 hover:text-green-600'
                }`}
              >
                <div
                  className={`text-2xl ${isActive ? 'bg-green-100' : 'group-hover:bg-gray-100'} w-12 h-12 rounded-full flex items-center justify-center`}
                >
                  {category.icon}
                </div>
                <span className="text-xs sm:text-sm font-medium text-center truncate w-full">{category.name}</span>
              </Link>
            );
          })}
        </div>
      </div>
    </div>
  );
}
