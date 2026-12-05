from typing import Optional, Sequence

from data import ProductSchema
from models.Product import Product as ProductModel
from sqlalchemy import func, or_, select, update
from sqlalchemy.ext.asyncio import AsyncSession
from utils.AppError import AppError
from utils.DbExceptionHandler import handle_db_exceptions
from utils.DbUtils import clean_data

ACTIVE = "1"


@handle_db_exceptions("Product Service")
async def commit_new_product(db: AsyncSession, product: ProductModel) -> ProductModel:
    db.add(product)
    await db.flush()
    await db.refresh(product)
    return product


@handle_db_exceptions("Product Service")
async def get_product_by_id(db: AsyncSession, product_id: str) -> Optional[ProductModel]:
    stmt = select(ProductModel).filter(ProductModel.id == product_id)
    result = await db.execute(stmt)
    return result.scalars().first()


@handle_db_exceptions("Product Service")
async def get_products_by_ids(db: AsyncSession, ids: Sequence[str]) -> dict[str, ProductModel]:
    if not ids:
        return {}
    result = await db.execute(select(ProductModel).filter(ProductModel.id.in_(list(ids))))
    return {p.id: p for p in result.scalars().all()}


@handle_db_exceptions("Product Service")
async def list_products(
    db: AsyncSession,
    category: Optional[str] = None,
    sub_type: Optional[str] = None,
    limit: int = 50,
    offset: int = 0,
):
    stmt = select(ProductModel).filter(ProductModel.status == ACTIVE)
    if category:
        stmt = stmt.filter(ProductModel.category == category)
    if sub_type:
        stmt = stmt.filter(ProductModel.sub_type == sub_type)
    stmt = stmt.order_by(ProductModel.name).limit(limit).offset(offset)
    result = await db.execute(stmt)
    return result.scalars().all()


@handle_db_exceptions("Product Service")
async def count_products(db: AsyncSession) -> int:
    return (await db.execute(select(func.count()).select_from(ProductModel))).scalar_one()


@handle_db_exceptions("Product Service")
async def search_products_sql(db: AsyncSession, q: str, category: Optional[str] = None, limit: int = 20):
    """Fallback search when Elasticsearch is not reachable."""
    like = f"%{q.lower()}%"
    stmt = select(ProductModel).filter(
        ProductModel.status == ACTIVE,
        or_(func.lower(ProductModel.name).like(like), func.lower(ProductModel.description).like(like)),
    )
    if category:
        stmt = stmt.filter(ProductModel.category == category)
    result = await db.execute(stmt.limit(limit))
    return result.scalars().all()


@handle_db_exceptions("Product Service")
async def get_product_by_subcategory(db: AsyncSession, subcategory: str):
    stmt = select(ProductModel).filter(ProductModel.sub_type == subcategory)
    result = await db.execute(stmt)
    return result.scalars().all()


@handle_db_exceptions("Product Service")
async def update_product(
    product_id: str, updated_product: ProductSchema.ProductUpdate, db: AsyncSession
) -> ProductModel:
    update_data = clean_data(updated_product.model_dump(exclude_unset=True))
    if not update_data:
        product = await get_product_by_id(db, product_id)
    else:
        await db.execute(
            update(ProductModel).where(ProductModel.id == product_id).values(update_data)
        )
        await db.flush()
        product = await get_product_by_id(db, product_id)
        if product is not None:
            await db.refresh(product)

    if not product:
        raise AppError(status_code=404, component="Product Service", message="Product not found")
    return product
