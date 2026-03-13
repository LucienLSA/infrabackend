#!/usr/bin/env python3

import os
from datetime import datetime
from lib.config import Config
from lib.baseline_api import get_baseline
from lib.path_api import path_api
from lib.cmd_api import cmd_api
from lib.action_api import action_api
from lib.run_api import run_api


class base_machine(Config):
    def __init__(self, after_boot=0):
        super().__init__()
        self.after_boot = after_boot
        self.attr = {}
        self.get_baseline = get_baseline
        self.cmd_api = cmd_api()
        self.path_api = path_api()
        self.action_api = action_api(self.after_boot)
        self.run_api = run_api()
        code, self.LOG_DIR, msg = self.path_api.get_path(self.LOG_DIR_NAME)

    def get_gpu(self):
        pass

    def log_write(self, logname, msg):
        ts = self.get_timestamp()
        with open(logname, "a") as f:
            f.write("{} {}\n".format(ts, msg))

    def get_timestamp(self):
        now = datetime.now()
        formatted = now.strftime("%Y%m%d%H%M%S")
        return formatted

if __name__ == '__main__':
    machine = base_machine()
    print(machine.action_api.get_action("NV_H2D"))
    print(machine.action_api.get_action("NV_H2D"))
    print(machine.action_api.run_action("NV_H2D"))
    #code, act_list, msg = machine.action_api.get_action("NV_H2D")
    #func = act_list[0]

