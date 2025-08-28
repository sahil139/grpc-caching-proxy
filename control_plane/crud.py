from sqlalchemy.orm import Session
from sqlalchemy import and_, or_
from typing import List, Optional
from . import models

def create_cache_rule(db: Session, rule: models.CacheRuleCreate) -> models.CacheRuleDB:
    db_rule = models.CacheRuleDB(
        url_pattern=rule.url_pattern,
        ttl=rule.ttl,
        method=rule.method
    )
    db.add(db_rule)
    db.commit()
    db.refresh(db_rule)
    return db_rule

def get_cache_rule(db: Session, rule_id: int) -> Optional[models.CacheRuleDB]:
    return db.query(models.CacheRuleDB).filter(models.CacheRuleDB.id == rule_id).first()

def get_cache_rules(db: Session, skip: int = 0, limit: int = 100) -> List[models.CacheRuleDB]:
    return db.query(models.CacheRuleDB).offset(skip).limit(limit).all()

def update_cache_rule(db: Session, rule_id: int, rule: models.CacheRuleUpdate) -> Optional[models.CacheRuleDB]:
    db_rule = get_cache_rule(db, rule_id)
    if not db_rule:
        return None
    
    update_data = rule.dict(exclude_unset=True)
    for field, value in update_data.items():
        setattr(db_rule, field, value)
    
    db.commit()
    db.refresh(db_rule)
    return db_rule

def delete_cache_rule(db: Session, rule_id: int) -> bool:
    db_rule = get_cache_rule(db, rule_id)
    if not db_rule:
        return False
    
    db.delete(db_rule)
    db.commit()
    return True

def get_cache_rules_by_pattern(db: Session, url_pattern: str) -> List[models.CacheRuleDB]:
    return db.query(models.CacheRuleDB).filter(
        models.CacheRuleDB.url_pattern == url_pattern
    ).all()

def get_cache_rules_by_method(db: Session, method: str) -> List[models.CacheRuleDB]:
    return db.query(models.CacheRuleDB).filter(
        or_(
            models.CacheRuleDB.method == method,
            models.CacheRuleDB.method == "*"
        )
    ).all()
