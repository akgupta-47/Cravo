"""Elasticsearch / OpenSearch product index.

The index uses an ngram analyzer (from the old reindex.py) so partial words
match: "choc" finds "Dark Chocolate". Products live in an index named
`products_v1`, reached through the alias `products`, so the mapping can be
changed later by building `products_v2` and swapping the alias.

Every function here is best effort: if Elasticsearch is down, callers fall
back to Postgres and the app keeps working.
"""

from typing import Optional

from database import get_es, search_engine
from logger import logger

ALIAS = "products"
INDEX = "products_v1"

INDEX_BODY = {
    "settings": {
        "analysis": {
            "analyzer": {
                "ngram_analyzer": {"tokenizer": "ngram_tokenizer", "filter": ["lowercase"]}
            },
            "tokenizer": {
                "ngram_tokenizer": {
                    "type": "ngram",
                    "min_gram": 3,
                    "max_gram": 4,
                    "token_chars": ["letter", "digit"],
                }
            },
        },
        "index": {"max_ngram_diff": 1},
    },
    "mappings": {
        "properties": {
            "name": {"type": "text", "analyzer": "ngram_analyzer", "search_analyzer": "standard"},
            "description": {"type": "text", "analyzer": "ngram_analyzer", "search_analyzer": "standard"},
            "category": {"type": "keyword"},
            "sub_type": {"type": "keyword"},
            "price": {"type": "double"},
        }
    },
}


def ensure_index() -> bool:
    try:
        es = get_es()
        if es.indices.exists_alias(name=ALIAS):
            return True
        if es.indices.exists(index=ALIAS):
            # an old plain index called "products" is in the way of the alias
            es.indices.delete(index=ALIAS)
        if not es.indices.exists(index=INDEX):
            es.indices.create(index=INDEX, body=INDEX_BODY)
        es.indices.put_alias(index=INDEX, name=ALIAS)
        return True
    except Exception as e:  # ES is optional
        logger.warning(f"Elasticsearch unavailable, search will use Postgres: {e}")
        return False


def _enum_value(v):
    return getattr(v, "value", v)


def to_document(product) -> dict:
    return {
        "id": product.id,
        "family_id": product.family_id,
        "image": product.image,
        "name": product.name,
        "description": product.description,
        "price": product.price,
        "unit": product.unit,
        "weight": product.weight,
        "category": _enum_value(product.category),
        "sub_type": _enum_value(product.sub_type),
        "status": product.status,
    }


def index_product(product) -> None:
    try:
        doc = to_document(product)
        if search_engine() == "opensearch":
            get_es().index(index=ALIAS, id=product.id, body=doc)
        else:
            get_es().index(index=ALIAS, id=product.id, document=doc)
    except Exception as e:
        logger.warning(f"Could not index product {product.id}: {e}")


def search(q: str, category: Optional[str] = None, size: int = 20) -> Optional[list[dict]]:
    """Return matching documents, or None if Elasticsearch could not be used."""
    must = [
        {
            "multi_match": {
                "query": q,
                "fields": ["name^3", "description"],
                "fuzziness": "AUTO",
            }
        }
    ]
    filters = [{"term": {"category": category}}] if category else []
    try:
        query = {"bool": {"must": must, "filter": filters}}
        if search_engine() == "opensearch":
            res = get_es().search(index=ALIAS, body={"query": query, "size": size})
        else:
            res = get_es().search(index=ALIAS, query=query, size=size)
        return [hit["_source"] for hit in res["hits"]["hits"]]
    except Exception as e:
        logger.warning(f"Search fell back to Postgres: {e}")
        return None
