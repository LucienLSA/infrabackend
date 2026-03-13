#!/usr/bin/env python3

from datetime import datetime
from lib.base_machine import base_machine
from lib.get_cpu import get_cpu
from lib.get_mem import get_mem
from lib.get_disk import disk_api
from lib.get_nic import nic_api
from lib.get_gpu import gpu_api
from lib.get_fru import fru_api


class Machine(base_machine):
    def __init__(self, after_boot=0):
        super().__init__(after_boot)
        self.attr = {}
        self.get_cpu = get_cpu
        self.get_mem = get_mem
        self.get_disk = disk_api()
        self.get_nic = nic_api()
        self.get_gpu = gpu_api()
        self.get_fru = fru_api()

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
    server = Machine()
    #print(server.action_api.get_action("NV_GPU_D2D_Perf"))
    #print(server.action_api.get_action("NV_GPU_D2H_Perf"))
    print(server.action_api.run_action("NV_GPU_DCGM_MEM_Stress"))
    #code, act_list, msg = machine.action_api.get_action("NV_H2D")
    #func = act_list[0]
