#!/usr/bin/env python3
"""
内存信息获取模块
"""

def get_mem():
    """获取内存信息"""
    try:
        import psutil
        memory = psutil.virtual_memory()
        return {
            "total": memory.total,
            "available": memory.available,
            "percent": memory.percent,
            "used": memory.used,
            "free": memory.free
        }
    except ImportError:
        return {
            "total": 0,
            "available": 0,
            "percent": 0.0,
            "used": 0,
            "free": 0
        }

