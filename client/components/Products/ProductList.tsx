'use client';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { catalog } from '@/lib/api';
import type { Product as ProductType } from '@/types/Product';
import Product from './Product';

export default function ProductList() {
  const params = useSearchParams();
  const q = params.get('q')?.trim() ?? '';
  const sub = params.get('sub') ?? '';

  const [products, setProducts] = useState<ProductType[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setProducts(null);
    setError(null);
    const path = q
      ? `/products/search?q=${encodeURIComponent(q)}`
      : `/products?limit=200${sub ? `&sub_type=${sub}` : ''}`;
    catalog<ProductType[]>(path)
      .then((p) => !cancelled && setProducts(p))
      .catch((e) => !cancelled && setError(e.message));
    return () => {
      cancelled = true;
    };
  }, [q, sub]);

  const heading = q ? `Results for “${q}”` : 'Favourite items from your hometown vendors';

  return (
    <div>
      <div className="mb-8">
        <p className="text-gray-600 text-lg">{heading}</p>
      </div>

      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-4 text-red-700">
          Could not load products: {error}. Is the catalog service running on port 8000?
        </div>
      )}

      {!products && !error && (
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-6">
          {Array.from({ length: 8 }).map((_, i) => (
            <div key={i} className="bg-white rounded-xl border h-72 animate-pulse" />
          ))}
        </div>
      )}

      {products && products.length === 0 && (
        <p className="text-gray-500">Nothing found. Try another search.</p>
      )}

      {products && products.length > 0 && (
        <div className="grid grid-cols-2 sm:grid-cols-2 lg:grid-cols-4 gap-6">
          {products.map((product) => (
            <Product key={product.id} product={product} />
          ))}
        </div>
      )}
    </div>
  );
}
