"""
GPU BURN测试API接口
"""
from fastapi import APIRouter, HTTPException, BackgroundTasks
from typing import List, Optional
import logging

from ..models.gpu_burn_models import (
    GPUBurnRequest, GPUBurnResponse, GPUBurnTest, 
    GPUBurnResult, TestStatus
)
from ..services.gpu_burn_service import GPUBurnService

logger = logging.getLogger(__name__)

router = APIRouter(prefix="/api/gpu-burn", tags=["GPU BURN"])

# 全局服务实例
gpu_burn_service = GPUBurnService()


@router.post("/test", response_model=GPUBurnResponse)
async def start_gpu_burn_test(request: GPUBurnRequest):
    """
    启动GPU BURN测试
    
    - **duration**: 测试持续时间（秒）
    - **memory_usage**: 内存使用率 (0.1-1.0)
    - **matrix_size**: 矩阵大小
    - **servers**: 目标服务器IP列表
    - **parallel_tests**: 是否并行测试
    """
    try:
        # 验证请求参数
        if not request.servers:
            raise HTTPException(status_code=400, detail="服务器列表不能为空")
        
        if request.duration <= 0:
            raise HTTPException(status_code=400, detail="测试持续时间必须大于0")
        
        if not (0.1 <= request.memory_usage <= 1.0):
            raise HTTPException(status_code=400, detail="内存使用率必须在0.1-1.0之间")
        
        # 启动测试
        test_id, message = await gpu_burn_service.start_test(request)
        
        # 估算测试时间
        estimated_duration = request.duration + 30  # 额外30秒用于部署和清理
        
        return GPUBurnResponse(
            test_id=test_id,
            status=TestStatus.PENDING,
            message=message,
            estimated_duration=estimated_duration
        )
        
    except Exception as e:
        logger.error(f"Failed to start GPU BURN test: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/test/{test_id}/status", response_model=GPUBurnTest)
async def get_test_status(test_id: str):
    """
    获取测试状态
    """
    try:
        test = await gpu_burn_service.get_test_status(test_id)
        if not test:
            raise HTTPException(status_code=404, detail="测试不存在")
        
        return test
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Failed to get test status: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/test/{test_id}/results", response_model=List[GPUBurnResult])
async def get_test_results(test_id: str):
    """
    获取测试结果
    """
    try:
        results = await gpu_burn_service.get_test_results(test_id)
        if results is None:
            raise HTTPException(status_code=404, detail="测试不存在")
        
        return results
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Failed to get test results: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.delete("/test/{test_id}")
async def cancel_test(test_id: str):
    """
    取消测试
    """
    try:
        success = await gpu_burn_service.cancel_test(test_id)
        if not success:
            raise HTTPException(status_code=404, detail="测试不存在或无法取消")
        
        return {"message": "测试已取消"}
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Failed to cancel test: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/tests", response_model=List[GPUBurnTest])
async def list_tests():
    """
    获取所有测试列表
    """
    try:
        tests = list(gpu_burn_service.active_tests.values())
        return tests
        
    except Exception as e:
        logger.error(f"Failed to list tests: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/servers/status")
async def get_servers_status(request: dict):
    """
    获取服务器状态
    """
    try:
        servers = request.get("servers", [])
        if not servers:
            raise HTTPException(status_code=400, detail="服务器列表不能为空")
        
        # 测试服务器连接
        connection_results = await gpu_burn_service.ssh_service.test_multiple_servers(servers)
        
        # 获取GPU信息
        server_info = []
        for server_ip in servers:
            success, message = connection_results[server_ip]
            
            if success:
                # 获取GPU信息
                gpu_success, gpu_info, gpu_error = await gpu_burn_service.ssh_service.get_gpu_info(server_ip)
                server_info.append({
                    "ip": server_ip,
                    "status": "online",
                    "gpu_count": len(gpu_info),
                    "gpu_info": gpu_info,
                    "message": message
                })
            else:
                server_info.append({
                    "ip": server_ip,
                    "status": "offline",
                    "gpu_count": 0,
                    "gpu_info": [],
                    "message": message
                })
        
        return server_info
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Failed to get servers status: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/cleanup")
async def cleanup_old_tests(max_age_hours: int = 24):
    """
    清理旧的测试记录
    """
    try:
        await gpu_burn_service.cleanup_old_tests(max_age_hours)
        return {"message": f"已清理超过{max_age_hours}小时的测试记录"}
        
    except Exception as e:
        logger.error(f"Failed to cleanup old tests: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/health")
async def health_check():
    """
    健康检查
    """
    return {
        "status": "healthy",
        "active_tests": len(gpu_burn_service.active_tests),
        "service": "GPU BURN Test Service"
    }
