from typing import Optional

import shortuuid
from data import ProductSchema
from database import get_db
from logger import logger
from middleware.authMiddleware import require_roles
from models.Product import Product as ProductModel
from services import ProductService as productService
from services import SearchService as searchService
from sqlalchemy.ext.asyncio import AsyncSession
from utils.AppError import AppError
from utils.ExceptionWrapper import handle_request

from fastapi import APIRouter, Depends, Query, Request

""" <-
@Controller = Product Controller
@Description = All the API spec related to Product CRUD operations.
               GET routes are public (see authMiddleware.PUBLIC_GET_PREFIXES).
@Tags = [Product]
-> """
# -------------------------------
""" <-
@RouterBase = /products
-> """
product_router = APIRouter(prefix="/products", tags=["Products"])

CATALOG_EDITORS = ("ADMIN", "VENDOR")


""" <-
@Router = /
@HttpMethod = GET
@Description = list active products, optionally filtered by category / sub type
-> """


@product_router.get("")
@handle_request
async def list_products(
    request: Request,
    category: Optional[ProductSchema.Category] = None,
    sub_type: Optional[ProductSchema.SubCategory] = None,
    limit: int = Query(50, ge=1, le=200),
    offset: int = Query(0, ge=0),
    db: AsyncSession = Depends(get_db),
) -> list[ProductSchema.ProductESearch]:
    products = await productService.list_products(
        db,
        category=category.value if category else None,
        sub_type=sub_type.value if sub_type else None,
        limit=limit,
        offset=offset,
    )
    return [ProductSchema.ProductESearch.model_validate(p) for p in products]


""" <-
@Router = /categories
@HttpMethod = GET
@Description = the category and sub type values the client can filter by
-> """


@product_router.get("/categories")
async def list_categories() -> dict:
    return {
        "categories": [c.value for c in ProductSchema.Category],
        "sub_types": [s.value for s in ProductSchema.SubCategory],
    }


""" <-
@Router = /search
@HttpMethod = GET
@Description = full text (ngram) search through Elasticsearch, Postgres ILIKE fallback
-> """


@product_router.get("/search")
@handle_request
async def search_products(
    request: Request,
    q: str = Query(..., min_length=1, max_length=50),
    category: Optional[ProductSchema.Category] = None,
    db: AsyncSession = Depends(get_db),
) -> list[ProductSchema.ProductESearch]:
    cat = category.value if category else None
    hits = searchService.search(q, category=cat)
    if hits is not None:
        return [ProductSchema.ProductESearch(**h) for h in hits]

    products = await productService.search_products_sql(db, q, category=cat)
    return [ProductSchema.ProductESearch.model_validate(p) for p in products]


""" <-
@Router = /subcategory/{subcategory}
@HttpMethod = GET
-> """


@product_router.get("/subcategory/{subcategory}")
@handle_request
async def get_product_by_subcategory(
    request: Request, subcategory: ProductSchema.SubCategory, db: AsyncSession = Depends(get_db)
) -> list[ProductSchema.ProductESearch]:
    products = await productService.get_product_by_subcategory(db, subcategory.value)
    return [ProductSchema.ProductESearch.model_validate(p) for p in products]


""" <-
@Router = /{id}
@HttpMethod = GET
@Description = full product details
-> """


@product_router.get("/{id}")
@handle_request
async def get_product(
    request: Request, id: str, db: AsyncSession = Depends(get_db)
) -> ProductSchema.ProductBase:
    product = await productService.get_product_by_id(db, id)
    if not product:
        raise AppError(status_code=404, component="Product Service", message=f"product with {id} not found")
    return product


""" <-
@Router = /new
@HttpMethod = POST
@Description = create a product (ADMIN / VENDOR) and index it for search
-> """


@product_router.post("/new", status_code=201)
@handle_request
async def new_product(
    request: Request,
    product_data: ProductSchema.ProductBase,
    db: AsyncSession = Depends(get_db),
    _user=Depends(require_roles(*CATALOG_EDITORS)),
) -> ProductSchema.ProductBase:
    logger.info("Received new product creation request")
    product_data.id = shortuuid.uuid()

    new = ProductModel(**product_data.model_dump(exclude={"created_at"}))
    await productService.commit_new_product(db, new)
    await db.commit()

    searchService.index_product(new)
    return new


""" <-
@Router = /update/{id}
@HttpMethod = PUT
@Description = partial update (ADMIN / VENDOR), re-indexed for search
-> """


@product_router.put("/update/{id}")
@handle_request
async def update_product(
    request: Request,
    id: str,
    update_product_fields: ProductSchema.ProductUpdate,
    db: AsyncSession = Depends(get_db),
    _user=Depends(require_roles(*CATALOG_EDITORS)),
) -> ProductSchema.ProductBase:
    updated = await productService.update_product(id, update_product_fields, db)
    await db.commit()
    searchService.index_product(updated)
    return updated
