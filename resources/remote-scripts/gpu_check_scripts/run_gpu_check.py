#!/usr/bin/env python3
"""
封装 gpu_check 脚本以便通过 stdin/stdout 调用。
从 stdin 读取 JSON 配置，执行 comprehensive_check，并把结果写到 stdout。
"""
import json
import sys
import os


def main():
    config_json = sys.stdin.read()
    try:
        config = json.loads(config_json) if config_json else None
    except json.JSONDecodeError:
        config = None

    script_dir = os.path.dirname(os.path.abspath(__file__))
    if script_dir not in sys.path:
        sys.path.insert(0, script_dir)

    try:
        from gpu_check import gpu_check
    except ImportError as exc:
        print(json.dumps({"error": f"无法导入 gpu_check: {exc}"}))
        sys.exit(1)

    checker = gpu_check()
    try:
        result = checker.comprehensive_check(config)
        print(json.dumps(result, ensure_ascii=False))
    except Exception as exc:
        print(json.dumps({"error": str(exc)}))
        sys.exit(2)


if __name__ == "__main__":
    main()
