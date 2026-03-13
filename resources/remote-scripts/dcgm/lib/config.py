#!/usr/bin/env python3

import os
import re
from datetime import datetime


class Config(object):
    def __init__(self):
        self.file_dir = os.path.dirname(os.path.abspath(__file__))
        self.ROOT_PATH = os.path.abspath(os.path.join(self.file_dir, ".."))
        self.PATH_JSON = os.path.join(self.ROOT_PATH, "conf", "path.json")
        self.CMD_JSON_NAME = "CMD_JSON"
        self.ACTIONS_JSON_NAME = "ACTIONS_JSON"
        self.BUILT_IN_CASE_DIR_NAME = "BUILT-IN-CASE-DIR"
        self.SHELL_CASE_DIR_NAME = "SHELL-CASE-DIR"
        self.PYTHON_CASE_DIR_NAME = "PYTHON-CASE-DIR"
        self.LOG_DIR_NAME = "LOGS_DIR"
        self.TMP_LIST_FILE = os.path.join(self.ROOT_PATH, "stress_machine.list")


    def time_to_sec(self, time_str):
        if type(time_str) is int or time_str.isdigit():
            return int(time_str)

        pattern = r"(?:(\d+)d)?(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?"
        match = re.fullmatch(pattern, time_str)
        if not match:
            #raise ValueError("无效的时间格式，示例: '1d2h30m45s'")
            return None

        d, h, m, s = match.groups()

        days = int(d) if d else 0
        hours = int(h) if h else 0
        minutes = int(m) if m else 0
        seconds = int(s) if s else 0

        return days * 86400 + hours * 3600 + minutes * 60 + seconds








