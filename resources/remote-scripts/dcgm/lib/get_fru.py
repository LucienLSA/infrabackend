#!/usr/bin/env python3

import os

from lib.base_machine import base_machine

class fru_api(base_machine):
    def __init__(self):
        super().__init__()
        self.fru = {
            "Manufacturer": "",
            "Product Name": "",
            "Serial Number": ""
        }

    def get_fru(self):
        # 安全地获取Product Name
        cmd_str = 'dmidecode -t 1| grep -i "Product Name:"'
        ret, output, msg = self.run_api.shell_run(cmd_str)
        if output and ':' in output:
            self.fru['Product Name'] = output.strip().split(':')[1].strip()
        else:
            self.fru['Product Name'] = "Unknown"

        # 安全地获取Manufacturer
        cmd_str = 'ipmitool fru list 0 | grep "Product Manufacturer"'
        ret, output, msg = self.run_api.shell_run(cmd_str)
        if output and ':' in output:
            self.fru['Manufacturer'] = output.strip().split(':')[1].strip()
        else:
            self.fru['Manufacturer'] = "Unknown"

        # 安全地获取Serial Number
        cmd_str = 'dmidecode -t 1| grep -i "Serial Number"'
        ret, output, msg = self.run_api.shell_run(cmd_str)
        if output and ':' in output:
            self.fru['Serial Number'] = output.strip().split(':')[1].strip()
        else:
            self.fru['Serial Number'] = "Unknown"

