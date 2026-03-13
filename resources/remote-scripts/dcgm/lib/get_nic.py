#!/usr/bin/env python3
"""
网络接口信息获取模块
"""

class nic_api:
    def __init__(self):
        pass
    
    def get_nic_info(self):
        """获取网络接口信息"""
        try:
            import psutil
            net_io = psutil.net_io_counters()
            return {
                "bytes_sent": net_io.bytes_sent,
                "bytes_recv": net_io.bytes_recv,
                "packets_sent": net_io.packets_sent,
                "packets_recv": net_io.packets_recv
            }
        except ImportError:
            return {
                "bytes_sent": 0,
                "bytes_recv": 0,
                "packets_sent": 0,
                "packets_recv": 0
            }

