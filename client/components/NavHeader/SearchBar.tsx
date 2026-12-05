'use client';
import { Search } from 'lucide-react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useEffect, useState } from 'react';
import { Input } from '@/components/ui/input';

/** Debounced search that drives `/?q=` (Elasticsearch on the catalog service). */
export default function SearchBar() {
  const router = useRouter();
  const params = useSearchParams();
  const [value, setValue] = useState(params.get('q') ?? '');

  useEffect(() => {
    const current = params.get('q') ?? '';
    if (value.trim() === current) return;
    const t = setTimeout(() => {
      router.replace(value.trim() ? `/?q=${encodeURIComponent(value.trim())}` : '/');
    }, 300);
    return () => clearTimeout(t);
  }, [value, params, router]);

  return (
    <div className="flex-1 max-w-lg mx-auto">
      <div className="relative">
        <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
        <Input
          type="search"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          placeholder="Search for products..."
          className="pl-10 pr-4 py-2 w-full rounded-full text-black border-gray-200 focus:border-green-500 focus:ring-green-500"
        />
      </div>
    </div>
  );
}
