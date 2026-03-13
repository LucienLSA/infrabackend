#!/usr/bin/env python3
"""
磁盘信息获取模块
"""

class disk_api:
    def __init__(self):
        pass
    
    def get_disk_info(self):
        """获取磁盘信息"""
        try:
            import psutil
            disk_usage = psutil.disk_usage('/')
            return {
                "total": disk_usage.total,
                "used": disk_usage.used,
                "free": disk_usage.free,
                "percent": (disk_usage.used / disk_usage.total) * 100
            }
        except ImportError:
            return {
                "total": 0,
                "used": 0,
                "free": 0,
                "percent": 0.0
            }

