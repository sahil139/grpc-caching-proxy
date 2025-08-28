from sqlalchemy import Column, Integer, String, DateTime, Text
from sqlalchemy.ext.declarative import declarative_base
from sqlalchemy.sql import func
from pydantic import BaseModel
from typing import Optional
from datetime import datetime

Base = declarative_base()

# SQLAlchemy Model
class CacheRuleDB(Base):
    __tablename__ = "cache_rules"
    
    id = Column(Integer, primary_key=True, index=True)
    url_pattern = Column(String(500), nullable=False, index=True)
    ttl = Column(Integer, nullable=False)  # TTL in seconds
    method = Column(String(10), nullable=False, default="*")  # HTTP method or * for all
    created_at = Column(DateTime(timezone=True), server_default=func.now())
    updated_at = Column(DateTime(timezone=True), onupdate=func.now())

# Pydantic Models for API
class CacheRuleBase(BaseModel):
    url_pattern: str
    ttl: int
    method: str = "*"

class CacheRuleCreate(CacheRuleBase):
    pass

class CacheRuleUpdate(BaseModel):
    url_pattern: Optional[str] = None
    ttl: Optional[int] = None
    method: Optional[str] = None

class CacheRuleResponse(CacheRuleBase):
    id: int
    created_at: datetime
    updated_at: Optional[datetime] = None
    
    class Config:
        from_attributes = True
