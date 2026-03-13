#!/usr/bin/env python3
"""
CPU信息获取模块
"""

def get_cpu():
    """获取CPU信息"""
    try:
        import psutil
        return {
            "cpu_count": psutil.cpu_count(),
            "cpu_percent": psutil.cpu_percent(interval=1),
            "cpu_freq": psutil.cpu_freq()._asdict() if psutil.cpu_freq() else {}
        }
    except ImportError:
        return {
            "cpu_count": 1,
            "cpu_percent": 0.0,
            "cpu_freq": {}
        }

