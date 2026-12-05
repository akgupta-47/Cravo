import { Suspense } from 'react';
import Header from '@/components/NavHeader/Header';
import Categories from '@/components/Categories/Categories';
import ProductList from '@/components/Products/ProductList';

export default function Page() {
  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <Suspense>
        <Categories />
      </Suspense>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <Suspense>
          <ProductList />
        </Suspense>
      </main>
    </div>
  );
}
