#!/usr/bin/env python3
"""
测试 Celery 并发处理能力的脚本

该脚本会：
1. 同时发送多个长时间运行的任务
2. 测量总执行时间
3. 验证任务是否并行执行
"""

import time
from python_celery_tasks import app


def test_concurrency():
    """测试并发处理能力"""
    print("=== Celery 并发测试 ===")
    
    # 定义要执行的任务数量
    task_count = 5
    # 每个任务的执行时间（秒）
    task_duration = 3
    
    print(f"准备发送 {task_count} 个任务，每个任务执行 {task_duration} 秒")
    print(f"如果串行执行，预计需要 {task_count * task_duration} 秒")
    print(f"如果并行执行（4个worker），预计需要约 {max(task_duration, (task_count + 3) // 4 * task_duration)} 秒")
    
    # 记录开始时间
    start_time = time.time()
    
    # 发送多个任务
    task_ids = []
    for i in range(task_count):
        task = app.send_task('tasks.long_running_task', args=[task_duration])
        task_ids.append(task.id)
        print(f"发送任务 {i+1}/{task_count}, ID: {task.id}")
    
    # 等待所有任务完成
    print("\n等待所有任务完成...")
    results = []
    for task_id in task_ids:
        task = app.AsyncResult(task_id)
        result = task.get(timeout=30)  # 设置超时时间
        results.append(result)
        print(f"任务 {task_id} 完成: {result['message']}")
    
    # 记录结束时间
    end_time = time.time()
    total_time = end_time - start_time
    
    print(f"\n=== 测试结果 ===")
    print(f"总执行时间: {total_time:.2f} 秒")
    print(f"预期串行时间: {task_count * task_duration} 秒")
    print(f"并发效率: {(task_count * task_duration / total_time):.2f}x")
    
    if total_time < task_count * task_duration * 0.8:
        print("✅ 测试通过: 任务并行执行成功")
    else:
        print("❌ 测试失败: 任务可能未并行执行")


def test_batch_tasks():
    """测试批量任务处理"""
    print("\n=== 批量任务测试 ===")
    
    # 发送不同类型的任务
    tasks = [
        ('tasks.add', [10, 20], "加法任务"),
        ('tasks.multiply', [5, 6], "乘法任务"),
        ('tasks.echo', ["Hello Celery"], "回显任务"),
        ('tasks.process_data', [[1, 2, 3, 4, 5]], "数据处理任务"),
        ('tasks.long_running_task', [2], "长时间运行任务"),
    ]
    
    start_time = time.time()
    
    # 发送所有任务
    task_results = []
    for task_name, args, description in tasks:
        task = app.send_task(task_name, args=args)
        task_results.append((task, description))
        print(f"发送 {description}")
    
    # 获取结果
    print("\n获取任务结果...")
    for task, description in task_results:
        result = task.get(timeout=10)
        print(f"{description} 结果: {result}")
    
    end_time = time.time()
    print(f"\n批量任务总执行时间: {end_time - start_time:.2f} 秒")


if __name__ == '__main__':
    try:
        test_concurrency()
        test_batch_tasks()
    except Exception as e:
        print(f"测试过程中出错: {e}")
