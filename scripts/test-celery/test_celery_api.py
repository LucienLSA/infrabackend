#!/usr/bin/env python3
"""
Celery API 接口测试脚本 (Python 版本)
用于测试 Celery 接口功能
"""

import requests
import json
import time
from typing import Dict, Any, List


class CeleryAPITester:
    """Celery API 测试器"""

    def __init__(self, base_url: str = "http://localhost:3000/api/v1/celery", token: str = ""):
        self.base_url = base_url
        self.token = token
        self.headers = {
            "Content-Type": "application/json",
            "Authorization": f"Bearer {token}"
        }
        self.test_results = []

    def print_test(self, message: str):
        """打印测试标题"""
        print(f"\n=== {message} ===")

    def print_success(self, message: str):
        """打印成功消息"""
        print(f"✓ {message}")

    def print_error(self, message: str):
        """打印错误消息"""
        print(f"✗ {message}")

    def test_call_task(self) -> bool:
        """测试同步调用任务"""
        self.print_test("测试同步调用任务 (tasks.add)")

        payload = {
            "task_name": "tasks.add",
            "args": [10, 20],
            "timeout": 10
        }

        try:
            response = requests.post(
                f"{self.base_url}/call",
                headers=self.headers,
                json=payload,
                timeout=15
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code == 200:
                data = response.json()
                if "result" in data and data["result"] == 30:
                    self.print_success("同步调用任务成功，结果正确")
                    return True
                else:
                    self.print_error("同步调用任务失败，结果不正确")
                    return False
            else:
                self.print_error(f"请求失败，状态码: {response.status_code}")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def test_call_task_async(self) -> bool:
        """测试异步调用任务"""
        self.print_test("测试异步调用任务 (tasks.multiply)")

        payload = {
            "task_name": "tasks.multiply",
            "args": [5, 6]
        }

        try:
            response = requests.post(
                f"{self.base_url}/call-async",
                headers=self.headers,
                json=payload,
                timeout=5
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code == 200:
                data = response.json()
                if "task_id" in data:
                    self.print_success("异步调用任务成功，返回 task_id")
                    return True
                else:
                    self.print_error("异步调用任务失败，未返回 task_id")
                    return False
            else:
                self.print_error(f"请求失败，状态码: {response.status_code}")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def test_long_running_task(self) -> bool:
        """测试长时间运行的任务"""
        self.print_test("测试长时间运行的任务 (tasks.long_running_task)")

        payload = {
            "task_name": "tasks.long_running_task",
            "args": [2],
            "timeout": 10
        }

        try:
            response = requests.post(
                f"{self.base_url}/call",
                headers=self.headers,
                json=payload,
                timeout=15
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code == 200:
                data = response.json()
                if "result" in data and "completed" in str(data["result"]):
                    self.print_success("长时间运行任务成功")
                    return True
                else:
                    self.print_error("长时间运行任务失败")
                    return False
            else:
                self.print_error(f"请求失败，状态码: {response.status_code}")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def test_process_data(self) -> bool:
        """测试数据处理任务"""
        self.print_test("测试数据处理任务 (tasks.process_data)")

        payload = {
            "task_name": "tasks.process_data",
            "args": [[1, 2, 3, 4, 5]],
            "timeout": 10
        }

        try:
            response = requests.post(
                f"{self.base_url}/call",
                headers=self.headers,
                json=payload,
                timeout=15
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code == 200:
                data = response.json()
                if "result" in data and "processed" in str(data["result"]):
                    self.print_success("数据处理任务成功")
                    return True
                else:
                    self.print_error("数据处理任务失败")
                    return False
            else:
                self.print_error(f"请求失败，状态码: {response.status_code}")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def test_echo_task(self) -> bool:
        """测试回显任务"""
        self.print_test("测试回显任务 (tasks.echo)")

        payload = {
            "task_name": "tasks.echo",
            "args": ["Hello from API"],
            "timeout": 10
        }

        try:
            response = requests.post(
                f"{self.base_url}/call",
                headers=self.headers,
                json=payload,
                timeout=15
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code == 200:
                data = response.json()
                if "result" in data and "Hello from API" in str(data["result"]):
                    self.print_success("回显任务成功")
                    return True
                else:
                    self.print_error("回显任务失败")
                    return False
            else:
                self.print_error(f"请求失败，状态码: {response.status_code}")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def test_concurrent_calls(self) -> bool:
        """测试并发调用多个任务"""
        self.print_test("测试并发调用多个任务")

        import threading

        results = []
        threads = []

        def send_request(request_id: int):
            """发送单个请求"""
            payload = {
                "task_name": "tasks.long_running_task",
                "args": [2]
            }

            try:
                response = requests.post(
                    f"{self.base_url}/call-async",
                    headers=self.headers,
                    json=payload,
                    timeout=5
                )

                if response.status_code == 200:
                    data = response.json()
                    if "task_id" in data:
                        results.append(request_id)
                        print(f"请求 {request_id}: 成功")
                    else:
                        print(f"请求 {request_id}: 失败")
                else:
                    print(f"请求 {request_id}: 失败，状态码 {response.status_code}")

            except Exception as e:
                print(f"请求 {request_id}: 异常 {e}")

        # 创建并启动5个并发请求
        for i in range(5):
            thread = threading.Thread(target=send_request, args=(i + 1,))
            threads.append(thread)
            thread.start()

        # 等待所有线程完成
        for thread in threads:
            thread.join()

        success_count = len(results)
        print(f"成功调用 {success_count}/5 个任务")

        if success_count == 5:
            self.print_success("并发调用测试成功")
            return True
        else:
            self.print_error("并发调用测试失败")
            return False

    def test_invalid_task(self) -> bool:
        """测试无效任务名称"""
        self.print_test("测试无效任务名称")

        payload = {
            "task_name": "tasks.invalid_task",
            "args": [],
            "timeout": 10
        }

        try:
            response = requests.post(
                f"{self.base_url}/call",
                headers=self.headers,
                json=payload,
                timeout=15
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code != 200:
                self.print_success("无效任务名称测试成功，正确返回错误")
                return True
            else:
                self.print_error("无效任务名称测试失败")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def test_missing_params(self) -> bool:
        """测试缺少必需参数"""
        self.print_test("测试缺少必需参数")

        payload = {
            "args": [10, 20]
        }

        try:
            response = requests.post(
                f"{self.base_url}/call",
                headers=self.headers,
                json=payload,
                timeout=5
            )

            print(f"响应状态码: {response.status_code}")
            print(f"响应内容: {json.dumps(response.json(), indent=2, ensure_ascii=False)}")

            if response.status_code != 200:
                self.print_success("缺少参数测试成功，正确返回错误")
                return True
            else:
                self.print_error("缺少参数测试失败")
                return False

        except Exception as e:
            self.print_error(f"请求异常: {e}")
            return False

    def run_all_tests(self) -> bool:
        """运行所有测试"""
        print("=" * 40)
        print("      Celery API 接口测试脚本")
        print("=" * 40)

        # 检查 API 连接
        self.print_test("检查 API 连接")
        try:
            response = requests.get(f"{self.base_url}/call", headers=self.headers, timeout=5)
            self.print_success("API 连接成功")
        except Exception as e:
            self.print_error(f"API 连接失败: {e}")
            return False

        # 执行测试
        tests = [
            self.test_call_task,
            self.test_call_task_async,
            self.test_long_running_task,
            self.test_process_data,
            self.test_echo_task,
            self.test_concurrent_calls,
            self.test_invalid_task,
            self.test_missing_params
        ]

        for test in tests:
            if not test():
                return False

        print("\n" + "=" * 40)
        self.print_success("所有测试通过！")
        print("=" * 40)
        return True


def main():
    """主函数"""
    import sys

    # 检查是否提供了 token
    if len(sys.argv) < 2:
        print("错误: 请提供认证 Token")
        print("用法: python test_celery_api.py <TOKEN>")
        sys.exit(1)

    token = sys.argv[1]
    base_url = sys.argv[2] if len(sys.argv) > 2 else "http://localhost:3000/api/v1/celery"

    # 创建测试器并运行测试
    tester = CeleryAPITester(base_url=base_url, token=token)
    success = tester.run_all_tests()

    sys.exit(0 if success else 1)


if __name__ == "__main__":
    main()
