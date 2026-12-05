import { Badge } from '@/components/ui/badge';
import { rupees } from '@/lib/api';
import type { Product as ProductType } from '@/types/Product';
import QuantityControl from '../Cart/QuantityControl';
import ProductImage from './ProductImage';

const pretty = (s?: string | null) => (s ?? '').replace(/_/g, ' ').toLowerCase();

export default function Product({ product }: { product: ProductType }) {
  return (
    <div className="bg-white rounded-xl shadow-sm border hover:shadow-md transition-shadow flex flex-col">
      <ProductImage
        image={product.image}
        name={product.name}
        subType={product.sub_type}
        category={product.category}
        className="aspect-square rounded-t-xl"
      />
      <div className="p-4 flex flex-col flex-1">
        <Badge variant="secondary" className="text-xs font-medium mb-2 w-fit capitalize">
          {pretty(product.sub_type === 'BASIC' ? product.category : product.sub_type)}
        </Badge>
        <h3 className="font-semibold text-gray-900 mb-1">{product.name}</h3>
        <p className="text-sm text-gray-600 mb-3 line-clamp-2">{product.description}</p>
        <div className="flex items-center justify-between mt-auto">
          <span className="text-lg font-bold text-gray-900">{rupees(product.price)}</span>
          <QuantityControl productId={product.id} compact />
        </div>
      </div>
    </div>
  );
}
