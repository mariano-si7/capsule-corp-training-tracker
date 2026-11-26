import os
from typing import List
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from fastembed import TextEmbedding
from fastembed.rerank.cross_encoder import TextCrossEncoder

app = FastAPI(title="Capsule Corp RAG Embedder & Reranker Service", version="1.0.0")

# Inicialización de modelos de FastEmbed (optimizados en ONNX)
EMBED_MODEL_NAME = os.getenv("EMBEDDING_MODEL", "BAAI/bge-small-en-v1.5")
RERANK_MODEL_NAME = os.getenv("RERANKER_MODEL", "BAAI/bge-reranker-base")

print(f"[Embedder Service] Cargando modelo de embeddings: {EMBED_MODEL_NAME}...")
embedding_model = TextEmbedding(model_name=EMBED_MODEL_NAME)

print(f"[Embedder Service] Cargando modelo de re-ranking: {RERANK_MODEL_NAME}...")
reranker_model = TextCrossEncoder(model_name=RERANK_MODEL_NAME)
print("[Embedder Service] Modelos cargados exitosamente.")

class EmbeddingRequest(BaseModel):
    texts: List[str]

class EmbeddingResponse(BaseModel):
    model: str
    dimensions: int
    embeddings: List[List[float]]

class RerankRequest(BaseModel):
    query: str
    documents: List[str]
    top_n: int = 3

class RerankResultItem(BaseModel):
    index: int
    relevance_score: float
    document: str

class RerankResponse(BaseModel):
    results: List[RerankResultItem]

@app.get("/health")
def health():
    return {"status": "ok", "embed_model": EMBED_MODEL_NAME, "rerank_model": RERANK_MODEL_NAME}

@app.post("/embeddings", response_model=EmbeddingResponse)
def get_embeddings(req: EmbeddingRequest):
    if not req.texts:
        raise HTTPException(status_code=400, detail="La lista de textos no puede estar vacía")
    
    # FastEmbed retorna un generador de numpy arrays
    raw_embeddings = list(embedding_model.embed(req.texts))
    float_embeddings = [emb.tolist() for emb in raw_embeddings]
    dims = len(float_embeddings[0]) if float_embeddings else 0

    return EmbeddingResponse(
        model=EMBED_MODEL_NAME,
        dimensions=dims,
        embeddings=float_embeddings
    )

@app.post("/rerank", response_model=RerankResponse)
def rerank(req: RerankRequest):
    if not req.query:
        raise HTTPException(status_code=400, detail="Query no puede estar vacía")
    if not req.documents:
        return RerankResponse(results=[])

    # FastEmbed reranker retorna generador de scores
    scores = list(reranker_model.rerank(req.query, req.documents))
    
    # Emparejar con índices y documentos
    ranked = []
    for idx, (doc, score) in enumerate(zip(req.documents, scores)):
        ranked.append(RerankResultItem(
            index=idx,
            relevance_score=float(score),
            document=doc
        ))
    
    # Ordenar por relevancia descendente
    ranked.sort(key=lambda x: x.relevance_score, reverse=True)
    top_results = ranked[:req.top_n]

    return RerankResponse(results=top_results)
