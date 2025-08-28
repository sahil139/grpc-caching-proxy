from fastapi import FastAPI, Depends, HTTPException, status
from fastapi.middleware.cors import CORSMiddleware
from sqlalchemy.orm import Session
from typing import List
import uvicorn

from . import crud, models, database

# Create FastAPI app
app = FastAPI(
    title="Cache Control Plane",
    description="Control plane service for managing cache rules",
    version="1.0.0"
)

# Add CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Create database tables on startup
@app.on_event("startup")
async def startup_event():
    database.create_tables()

# Health check endpoint
@app.get("/health")
async def health_check():
    return {"status": "healthy", "service": "cache-control-plane"}

# Create cache rule
@app.post("/rules", response_model=models.CacheRuleResponse, status_code=status.HTTP_201_CREATED)
async def create_cache_rule(
    rule: models.CacheRuleCreate,
    db: Session = Depends(database.get_db)
):
    try:
        db_rule = crud.create_cache_rule(db, rule)
        return db_rule
    except Exception as e:
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail=f"Failed to create cache rule: {str(e)}"
        )

# Get all cache rules
@app.get("/rules", response_model=List[models.CacheRuleResponse])
async def get_cache_rules(
    skip: int = 0,
    limit: int = 100,
    db: Session = Depends(database.get_db)
):
    rules = crud.get_cache_rules(db, skip=skip, limit=limit)
    return rules

# Get specific cache rule
@app.get("/rules/{rule_id}", response_model=models.CacheRuleResponse)
async def get_cache_rule(
    rule_id: int,
    db: Session = Depends(database.get_db)
):
    rule = crud.get_cache_rule(db, rule_id)
    if not rule:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail="Cache rule not found"
        )
    return rule

# Update cache rule
@app.put("/rules/{rule_id}", response_model=models.CacheRuleResponse)
async def update_cache_rule(
    rule_id: int,
    rule: models.CacheRuleUpdate,
    db: Session = Depends(database.get_db)
):
    updated_rule = crud.update_cache_rule(db, rule_id, rule)
    if not updated_rule:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail="Cache rule not found"
        )
    return updated_rule

# Delete cache rule
@app.delete("/rules/{rule_id}", status_code=status.HTTP_204_NO_CONTENT)
async def delete_cache_rule(
    rule_id: int,
    db: Session = Depends(database.get_db)
):
    success = crud.delete_cache_rule(db, rule_id)
    if not success:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail="Cache rule not found"
        )

# Get cache rules by URL pattern
@app.get("/rules/pattern/{url_pattern}", response_model=List[models.CacheRuleResponse])
async def get_cache_rules_by_pattern(
    url_pattern: str,
    db: Session = Depends(database.get_db)
):
    rules = crud.get_cache_rules_by_pattern(db, url_pattern)
    return rules

# Get cache rules by HTTP method
@app.get("/rules/method/{method}", response_model=List[models.CacheRuleResponse])
async def get_cache_rules_by_method(
    method: str,
    db: Session = Depends(database.get_db)
):
    rules = crud.get_cache_rules_by_method(db, method)
    return rules

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8000)
