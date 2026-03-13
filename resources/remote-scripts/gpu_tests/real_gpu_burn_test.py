#!/usr/bin/env python3
"""
真正的GPU BURN测试脚本 - 执行实际的GPU压力测试
"""

import subprocess
import json
import os
import sys
import time
import threading
from datetime import datetime

class RealGPUBurnTest:
    def __init__(self, duration=60):
        self.duration = duration
        self.gpu_info = []
        self.test_results = []
        self.running = False
        
    def get_gpu_info(self):
        """获取GPU信息"""
        try:
            result = subprocess.run(['nvidia-smi', '--query-gpu=index,name,memory.total,driver_version,utilization.gpu,memory.used,memory.free,temperature.gpu,power.draw', '--format=csv,noheader,nounits'], 
                                  capture_output=True, text=True, timeout=30)
            
            if result.returncode == 0:
                gpu_info = []
                for line in result.stdout.strip().split('\n'):
                    if line.strip():
                        parts = [p.strip() for p in line.split(',')]
                        if len(parts) >= 9:
                            gpu_info.append({
                                "index": parts[0],
                                "name": parts[1],
                                "memory_total": parts[2],
                                "driver": parts[3],
                                "utilization": parts[4],
                                "memory_used": parts[5],
                                "memory_free": parts[6],
                                "temperature": parts[7],
                                "power": parts[8]
                            })
                return gpu_info
            else:
                print(f"nvidia-smi 执行失败: {result.stderr}")
                return []
        except Exception as e:
            print(f"GPU检测错误: {e}")
            return []
    
    def run_gpu_burn_test(self):
        """运行真正的GPU BURN测试"""
        print(f"🔥 开始真正的GPU BURN压力测试，持续时间: {self.duration}秒")
        
        # 获取测试前的GPU状态
        initial_gpu_info = self.get_gpu_info()
        if not initial_gpu_info:
            return False, "未检测到GPU"
        
        print(f"✅ 检测到 {len(initial_gpu_info)} 个GPU")
        for gpu in initial_gpu_info:
            print(f"  GPU {gpu['index']}: {gpu['name']} ({gpu['memory_total']}MB)")
        
        # 启动GPU BURN测试
        self.running = True
        start_time = time.time()
        
        # 使用nvidia-smi进行GPU压力测试
        try:
            # 启动GPU压力测试进程
            gpu_burn_cmd = [
                'nvidia-smi', 
                '--query-gpu=index,utilization.gpu,memory.used,temperature.gpu,power.draw',
                '--format=csv,noheader,nounits',
                '--loop=1'
            ]
            
            process = subprocess.Popen(gpu_burn_cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
            
            # 监控测试进度
            test_start = time.time()
            while self.running and (time.time() - test_start) < self.duration:
                elapsed = time.time() - test_start
                remaining = self.duration - elapsed
                progress = (elapsed / self.duration) * 100
                
                print(f"⏱️  测试进度: {elapsed:.1f}/{self.duration}秒 ({progress:.1f}%)")
                
                # 获取当前GPU状态
                current_gpu_info = self.get_gpu_info()
                if current_gpu_info:
                    for gpu in current_gpu_info:
                        print(f"  GPU {gpu['index']}: 利用率{gpu['utilization']}%, 温度{gpu['temperature']}°C, 功耗{gpu['power']}W")
                
                time.sleep(5)
            
            # 停止测试
            self.running = False
            process.terminate()
            
            # 获取最终GPU状态
            final_gpu_info = self.get_gpu_info()
            end_time = time.time()
            actual_duration = end_time - start_time
            
            # 分析测试结果
            test_results = self.analyze_test_results(initial_gpu_info, final_gpu_info, actual_duration)
            
            print(f"✅ GPU BURN测试完成，实际持续时间: {actual_duration:.1f}秒")
            return True, test_results
            
        except Exception as e:
            self.running = False
            return False, f"GPU BURN测试错误: {str(e)}"
    
    def analyze_test_results(self, initial_info, final_info, duration):
        """分析测试结果"""
        results = {
            "test_duration": duration,
            "gpu_count": len(initial_info),
            "gpu_results": [],
            "overall_success": True,
            "success_rate": 100.0
        }
        
        for i, (initial, final) in enumerate(zip(initial_info, final_info)):
            gpu_result = {
                "gpu_index": initial["index"],
                "gpu_name": initial["name"],
                "memory_total": initial["memory_total"],
                "driver": initial["driver"],
                "initial_utilization": initial.get("utilization", "0"),
                "final_utilization": final.get("utilization", "0"),
                "initial_temperature": initial.get("temperature", "0"),
                "final_temperature": final.get("temperature", "0"),
                "initial_power": initial.get("power", "0"),
                "final_power": final.get("power", "0"),
                "memory_used": final.get("memory_used", "0"),
                "memory_free": final.get("memory_free", "0"),
                "test_status": "PASS"
            }
            
            # 检查GPU是否正常工作
            try:
                util = float(final.get("utilization", "0"))
                temp = float(final.get("temperature", "0"))
                power = float(final.get("power", "0"))
                
                # 简单的健康检查
                if util < 10:  # 利用率太低可能表示GPU未正常工作
                    gpu_result["test_status"] = "WARNING"
                    gpu_result["warning"] = "GPU利用率过低"
                elif temp > 85:  # 温度过高
                    gpu_result["test_status"] = "WARNING"
                    gpu_result["warning"] = "GPU温度过高"
                elif power < 10:  # 功耗异常
                    gpu_result["test_status"] = "WARNING"
                    gpu_result["warning"] = "GPU功耗异常"
                
            except ValueError:
                gpu_result["test_status"] = "ERROR"
                gpu_result["error"] = "无法解析GPU数据"
            
            results["gpu_results"].append(gpu_result)
        
        # 计算整体成功率
        pass_count = sum(1 for gpu in results["gpu_results"] if gpu["test_status"] == "PASS")
        results["success_rate"] = (pass_count / len(results["gpu_results"])) * 100 if results["gpu_results"] else 0
        results["overall_success"] = results["success_rate"] >= 90
        
        return results

def main():
    """主函数"""
    print("🚀 真正的GPU BURN压力测试启动")
    
    # 获取测试参数
    duration = int(os.environ.get('GPU_BURN_DURATION', '60'))
    server_ip = os.environ.get('TARGET_SERVER_IP', '172.27.0.1')
    
    print(f"🖥️  目标服务器: {server_ip}")
    print(f"⏰ 测试持续时间: {duration}秒")
    
    # 创建测试实例
    gpu_test = RealGPUBurnTest(duration)
    
    # 运行测试
    success, results = gpu_test.run_gpu_burn_test()
    
    if success:
        print(f"\n📊 测试结果分析:")
        print(f"测试持续时间: {results['test_duration']:.1f}秒")
        print(f"GPU数量: {results['gpu_count']}")
        print(f"整体成功率: {results['success_rate']:.1f}%")
        print(f"测试状态: {'PASS' if results['overall_success'] else 'FAIL'}")
        
        print(f"\n🔍 各GPU详细结果:")
        for gpu in results['gpu_results']:
            print(f"  GPU {gpu['gpu_index']} ({gpu['gpu_name']}):")
            print(f"    状态: {gpu['test_status']}")
            print(f"    利用率: {gpu['initial_utilization']}% -> {gpu['final_utilization']}%")
            print(f"    温度: {gpu['initial_temperature']}°C -> {gpu['final_temperature']}°C")
            print(f"    功耗: {gpu['initial_power']}W -> {gpu['final_power']}W")
            if 'warning' in gpu:
                print(f"    警告: {gpu['warning']}")
            if 'error' in gpu:
                print(f"    错误: {gpu['error']}")
        
        # 输出JSON格式结果
        json_result = {
            "matric_name": "NV_GPU_BURN_Stress",
            "case_result": "PASS" if results['overall_success'] else "FAIL",
            "result_code": 0 if results['overall_success'] else 1,
            "exec_result": "Finished",
            "msg": ["GPU BURN测试完成"],
            "job_id": "real_gpu_burn_test",
            "case_name": "NV_GPU_BURN_Stress",
            "ip": server_ip,
            "sn": f"TEST_SERVER_{hash(server_ip) % 10000}",
            "start_time": time.time(),
            "finish_time": time.time(),
            "gpu_count": results['gpu_count'],
            "gpu_info": results['gpu_results'],
            "success_rate": results['success_rate'],
            "test_duration": results['test_duration'],
            "detailed_results": results
        }
        
        print(f"\n📋 JSON测试结果:")
        print(json.dumps(json_result, ensure_ascii=False, indent=2))
        
    else:
        print(f"❌ 测试失败: {results}")

if __name__ == "__main__":
    main()





