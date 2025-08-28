#!/usr/bin/env python3
"""
Run script for the Cache Control Plane service
"""

import uvicorn
from main import app

if __name__ == "__main__":
    print("Starting Cache Control Plane service...")
    print("API Documentation: http://localhost:8000/docs")
    print("Health Check: http://localhost:8000/health")
    
    uvicorn.run(
        app,
        host="0.0.0.0",
        port=8000,
        reload=True,
        log_level="info"
    )
