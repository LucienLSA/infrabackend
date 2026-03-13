#!/usr/bin/env python3

import os

from lib.base_machine import base_machine

class gpu_api(base_machine):
    def __init__(self):
        super().__init__()
        self.device_list = {}
        self.vendor_remap = {
            "10de": "NVIDIA",
            "1002": "AMD",
            "8086": "Intel",
            "102b": "Matrox",
            "15ad": "VMware"
        }

    def get_gpu(self):
        gpu_res = {
            'hw_detail': {},
            'active_conf': {
                'summary': {},
                'detail': {}
            },
            'summary': {"detail": [], "number": "", 'topo': ""},
        }
        cmd_str = "nvidia-smi --query-gpu index,name,gpu_bus_id,ecc.mode.current,ecc.errors.uncorrected.aggregate.sram,ecc.errors.uncorrected.aggregate.dram,remapped_rows.uncorrectable,remapped_rows.pending,remapped_rows.failure,vbios_version --format=csv,noheader"
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True)
        for aline in output:
            aline = aline.strip()
            alist = aline.split(',')
            gpu_index = "GPU{}".format(alist[0])
            gpu_res['hw_detail'][gpu_index] = {
                "Manufacturer": "",
                "Vendor": "",
                "Device": "",
                "SVendor": "",
                "SDevice": ""
            }
            gpu_res['active_conf']["detail"][gpu_index] = {
                "index": "",
                "gpu_name": "",
                "gpuid": "",
                "bus_id": "",
                "Rev": "",
                "NUMANode": "",
                "gpumem": "",
                "Architecture": "",
                "Persistence Mode": "",
                "Serial Number": "",
                "GPU UUID": "",
                "VBIOS Version": "",
                "Board Part Number": "",
                "GPU Part Number": "",
                "Image Version": "",
                "PCIe Generation Max": "",
                "PCIe Generation Current": "",
                "Card Link Width Max": "",
                "Card Link Width Current": "",
                "Performance State": "",
                "memory": "",
                "ECC Mode Current": "",
                "ECC Mode Pending": "",
                "Sram Volatile Correctable": "",
                "Sram Volatile Uncorrectable": "",
                "Sram Aggregate Correctable": "",
                "Sram Aggregate Uncorrectable": "",
                "Dram Volatile Correctable": "",
                "Dram Volatile Uncorrectable": "",
                "Dram Aggregate Correctable": "",
                "Dram Aggregate Uncorrectable": "",
                "Remapped Rows CE": "",
                "Remapped Rows UE": "",
                "Remapped Rows Pending": "",
                "Remapping Failure Occurred": "",
                "GPU Current Temperature": "",
                "Memory Current Temperature": "",
                "GPU Power Readings": "",
                "Memory Power Readings": "",
                "Graphics Clocks": "",
                "Memory Clocks": "",
                "nvlink number": "",
                "nvlink speed": ""
            }
            bus_id = alist[2].strip()
            gpu_res['active_conf']["detail"][gpu_index]['index'] = alist[0].strip()
            gpu_res['active_conf']["detail"][gpu_index]['gpu_name'] = alist[1].strip()
            gpu_res['active_conf']["detail"][gpu_index]['bus_id'] = alist[2].strip()
            gpu_res['active_conf']["detail"][gpu_index]['ECC Mode Current'] = alist[3].strip()
            gpu_res['active_conf']["detail"][gpu_index]['Sram Aggregate Uncorrectable'] = alist[4].strip()
            gpu_res['active_conf']["detail"][gpu_index]['Dram Aggregate Uncorrectable'] = alist[5].strip()
            gpu_res['active_conf']["detail"][gpu_index]['Remapped Rows UE'] = alist[6].strip()
            gpu_res['active_conf']["detail"][gpu_index]['Remapped Rows Pending'] = alist[7].strip()
            gpu_res['active_conf']["detail"][gpu_index]['Remapping Failure Occurred'] = alist[8].strip()
            gpu_res['active_conf']["detail"][gpu_index]['VBIOS Version'] = alist[9].strip()

            cmd_str = 'lspci -Dnmvs {}'.format(bus_id)
            ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True)
            for aline in output:
                aline = aline.strip()
                for akey in gpu_res['hw_detail'][gpu_index]:
                    tmp_key = akey + ":"
                    if aline.startswith(tmp_key):
                        gpu_res['hw_detail'][gpu_index][akey] = aline.split(":")[1].strip()

                for akey in gpu_res['active_conf']['detail'][gpu_index]:
                    tmp_key = akey + ":"
                    if aline.startswith(tmp_key):
                        tmp_value = aline.split(":")[1].strip()
                        gpu_res['active_conf']['detail'][gpu_index][akey] = tmp_value

            if not gpu_res['hw_detail'][gpu_index]['Manufacturer']:
                if gpu_res['hw_detail'][gpu_index]['Vendor']:
                    v_id = gpu_res['hw_detail'][gpu_index]['Vendor']
                    if v_id and v_id in self.vendor_remap:
                        gpu_res['hw_detail'][gpu_index]['Manufacturer'] = self.vendor_remap[v_id]


        sum_res = []
        for akey in gpu_res['hw_detail']:
            tmp_value = gpu_res['hw_detail'][akey]
            if not sum_res:
                sum_res = [{"conf": tmp_value, "number": 1, "devs": [akey]}]
            else:
                match_flag = False
                for a_col in sum_res:
                    if a_col["conf"] == tmp_value:
                        match_flag = True
                        a_col["number"] = a_col["number"] + 1
                        a_col["devs"].append(akey)
                if not match_flag:
                    tmp_sum = {"conf": tmp_value, "number": 1, "devs": [akey]}
                    sum_res.append(tmp_sum)

        gpu_res['summary']['detail'] = sum_res
        gpu_res['summary']['number'] = len(sum_res)

        return gpu_res






if __name__ == '__main__':
    api = gpu_api()
    print(api.get_gpu())
