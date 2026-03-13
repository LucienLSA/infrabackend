#!/usr/bin/env python3
"""
基线API模块
"""

def get_baseline():
    """获取基线数据"""
    return {
        "cpu_usage": 0.0,
        "memory_usage": 0.0,
        "gpu_usage": 0.0,
        "gpu_memory_usage": 0.0,
        "temperature": 0.0
    }

