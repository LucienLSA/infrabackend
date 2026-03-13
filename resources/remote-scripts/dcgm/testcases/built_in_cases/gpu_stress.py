from cmath import phase
from telnetlib import theNULL

from lib.machine import Machine
import time, os
import json
import random

class gpu_stress(Machine):
    def __init__(self):
        super().__init__()
        self.res = {}
        self.get_fru.get_fru()
        ret, self.RUN_DIR, msg = self.path_api.get_path("RUN_DIR")


    def inst_dcgm(self):
        cmd_str = "nvidia-smi -pm 1"
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout=30)

        cmd_str = "ps -ef | grep nv-hostengine | grep -v grep |awk '{print \"kill -9 \"$2 }' | sh"
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')

        dir_name = "PACKAGES_DIR"
        code, package_dir, msg = self.path_api.get_path(dir_name)
        cmd_str = "cd {};apt install -y ./datacenter-gpu-manager-4-core_4.2.3_amd64.deb ./datacenter-gpu-manager-4-cuda12_4.2.3_amd64.deb".format(package_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='6m')
        if ret != 0:
            return False, 'run cmd [{}] FAILED'.format(cmd_str)

        cmd_str = "systemctl start nvidia-dcgm"
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='1m')

        time.sleep(30)

        cmd_str = "systemctl is-active nvidia-dcgm"
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='10')
        dcgm_state = output.strip()
        if dcgm_state != 'active':
            return False, 'run cmd [systemctl start nvidia-dcgm] FAILED'
        return True, 'run cmd [{}] Successfully'.format(cmd_str)

    def dcgm_r4(self, **kwargs):
        self.init_res('NV_GPU_DCGM_R4_Stress')
        ret, output = self.inst_dcgm()
        if not ret:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            self.res['result_message'].append(output)
            return self.res

        timeout = 8400
        cmd_str = "dcgmi diag -r 4"
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout=timeout)
        print(output)
        self.res['stress_detail'] = output
        self.res['value_from_collected'] = 'PASS'
        self.res['result_code'] = 0
        self.res['case_result'] = "PASS"

        if not output:
            self.res['value_from_collected'] = 'FAIL'
            self.res['result_code'] = 0
            self.res['case_result'] = "FAIL"
            self.res['result_message'].append("DCGMI diag r4 result failed. Result is empty.")
            return self.res

        for aline in output.splitlines():
            if 'FAIL' in aline.upper():
                self.res['value_from_collected'] = 'FAIL'
                self.res['result_code'] = 0
                self.res['case_result'] = "FAIL"
                self.res['result_message'].append("DCGMI diag r4 result failed")
                break

        return self.res

    def dcgm_mem(self, stress_time=None, **kwargs):
        self.init_res('NV_GPU_DCGM_MEM_Stress')
        if not stress_time:
            stress_time = 1800
        else:
            stress_time = self.time_to_sec(stress_time)
        ret, output = self.inst_dcgm()
        if not ret:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            self.res['result_message'].append(output)
            return self.res

        code, cmd_str, msg = self.cmd_api.get_cmd('dcgm_mem')
        cmd_str = cmd_str[0].strip() % stress_time
        timeout = int(stress_time * 1.2)
        if timeout < 1200:
            timeout = 1200
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout=timeout)
        print(output)
        self.res['stress_detail'] = output
        self.res['value_from_collected'] = 'PASS'
        self.res['result_code'] = 0
        self.res['case_result'] = "PASS"

        try:
            dcgm_json = json.loads(output)
        except Exception as e:
            self.res['value_from_collected'] = 'FAIL'
            self.res['result_code'] = 100002
            self.res['case_result'] = "FAIL"
            self.res['result_message'].append("dcgmi result is not json format")
            return self.res

        try:
            soft_status = dcgm_json["DCGM Diagnostic"]["test_categories"][0]["tests"][0]["test_summary"]["status"]
            if soft_status != "Pass":
                self.res['value_from_collected'] = 'FAIL'
                self.res['result_code'] = 100003
                self.res['case_result'] = "FAIL"
                msg = 'dcgmi diag memtet software result [{}] is not Pass'.format(soft_status)
                self.res['result_message'].append(msg)
        except Exception as e:
            self.res['value_from_collected'] = 'FAIL'
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = '{} index not found'.format('dcgm_json["DCGM Diagnostic"]["test_categories"][0]["tests"][0]["test_summary"]["status"]')
            self.res['result_message'].append(msg)

        try:
            soft_status = dcgm_json["DCGM Diagnostic"]["test_categories"][1]["tests"][0]["test_summary"]["status"]
            if soft_status != "Pass":
                self.res['value_from_collected'] = 'FAIL'
                self.res['result_code'] = 100003
                self.res['case_result'] = "FAIL"
                msg = 'dcgmi diag memtet memtest result [{}] is not Pass'.format(soft_status)
                self.res['result_message'].append(msg)
        except Exception as e:
            self.res['value_from_collected'] = 'FAIL'
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = '{} index not found'.format('dcgm_json["DCGM Diagnostic"]["test_categories"][1]["tests"][0]["test_summary"]["status"]')
            self.res['result_message'].append(msg)

        return self.res

    def memg80(self, **kwargs):
        self.init_res('NV_GPU_MEMG80_Stress')
        self.res['baseline'] = 0
        self.res['value_from_collected'] = 0
        tmp_package = 'memg80'
        ret, self.RUN_DIR, msg = self.path_api.get_path("RUN_DIR")
        tmp_run_dir = os.path.join(self.RUN_DIR, tmp_package)
        cmd_str = "mkdir -p {}".format(tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')

        unit_info = self.get_gpu.get_gpu()
        if not unit_info:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        if "hw_detail" not in unit_info.keys():
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        print(unit_info["hw_detail"])
        if not unit_info["hw_detail"]:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res

        gpu_list = unit_info["hw_detail"].keys()

        ret, package_path, msg = self.path_api.get_path("FILE_memg80")
        if not os.path.isfile(package_path):
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'memG80 file [{}] not found'.format(package_path)
            self.res['result_message'].append(msg)
            return self.res
        tar_name = os.path.basename(package_path)
        tar_dir = tar_name.replace('.tgz', '')

        cmd_str = "cp -p {} {}/".format(package_path, tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='60')
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100002
            self.res['case_result'] = "FAIL"
            msg = 'RUN CMD [{}] failed'.format(cmd_str)
            self.res['result_message'].append(msg)
            return self.res

        cmd_str = "cd {};tar -xzf {}".format(tmp_run_dir, tar_name)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='60')
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100003
            self.res['case_result'] = "FAIL"
            msg = 'RUN CMD [{}] failed'.format(cmd_str)
            self.res['result_message'].append(msg)
            return self.res

        end_path = os.path.join(tmp_run_dir, tar_dir)
        if not os.path.isdir(end_path):
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'memG80 run dir [{}] not found'.format(package_path)
            self.res['result_message'].append(msg)
            return self.res

        cmd_str = "cd {};make -f Makefiles/Makefile.linux64".format(end_path)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='300')
        print(output)
        print(msg)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = '{} build [{}] failed in [{}]'.format(tmp_package, cmd_str, end_path)
            self.res['result_message'].append(msg)
            return self.res

        self.res['value_from_collected'] = 0
        self.res['result_code'] = 0
        self.res['case_result'] = "PASS"
        for akey in gpu_list:
            gpu_index = akey.replace("GPU", "")
            cmd_str = "cd {};./memtestG80 --gpu {} 1024 10".format(end_path, gpu_index)
            ret, output, msg = self.run_api.shell_run(cmd_str, timeout=300)
            print(output)

            if ret != 0:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] run memG80 failed'.format(akey)
                print(msg)
                self.res['result_message'].append(msg)
                continue
            if not output:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] memG80 result is None'.format(akey)
                print(msg)
                self.res['result_message'].append(msg)
                continue

            output = output.splitlines()
            tmp_count = None
            for aline in output:
                aline = aline.strip()
                if 'Final error count' in aline:
                    tmp_count = aline.split()[-2]
            if not tmp_count:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] memG80 result Final error count None'.format(akey)
                print(msg)
                self.res['result_message'].append(msg)
                continue

            if not tmp_count.isdigit():
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] memG80 result Final error count [{}] is not digit'.format(akey, tmp_count)
                print(msg)
                self.res['result_message'].append(msg)
                continue
            tmp_count = int(tmp_count)
            if tmp_count != 0:
                if not self.res['value_from_collected'] or  tmp_count > self.res['value_from_collected']:
                    self.res['value_from_collected'] = tmp_count
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] memG80 result Final error count [{}] is not 0'.format(akey, tmp_count)
                print(msg)
                self.res['result_message'].append(msg)
                continue
        return self.res

    def gpu_burn(self, **kwargs):
        self.init_res('NV_GPU_BURN_Stress')
        self.res['baseline'] = 'OK'
        self.res['value_from_collected'] = 'OK'
        tmp_package = 'gpu_burn'
        ret, self.RUN_DIR, msg = self.path_api.get_path("RUN_DIR")
        tmp_run_dir = os.path.join(self.RUN_DIR, tmp_package)
        cmd_str = "mkdir -p {}".format(tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')

        unit_info = self.get_gpu.get_gpu()
        if not unit_info:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        if "hw_detail" not in unit_info.keys():
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        print(unit_info["hw_detail"])
        if not unit_info["hw_detail"]:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res

        gpu_list = unit_info["hw_detail"].keys()

        ret, package_path, msg = self.path_api.get_path("FILE_gpu_burn")
        if not os.path.isfile(package_path):
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = '{} file [{}] not found'.format(tmp_package, package_path)
            self.res['result_message'].append(msg)
            return self.res
        tar_name = os.path.basename(package_path)
        tar_dir = tar_name.replace('.tgz', '')

        cmd_str = "cp -p {} {}/".format(package_path, tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='5')
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100002
            self.res['case_result'] = "FAIL"
            msg = 'RUN CMD [{}] failed'.format(cmd_str)
            self.res['result_message'].append(msg)
            return self.res

        cmd_str = "cd {};tar -xzf {}".format(tmp_run_dir, tar_name)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='60')
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100003
            self.res['case_result'] = "FAIL"
            msg = 'RUN CMD [{}] failed'.format(cmd_str)
            self.res['result_message'].append(msg)
            return self.res

        end_path = os.path.join(tmp_run_dir, tar_dir)
        if not os.path.isdir(end_path):
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'memG80 run dir [{}] not found'.format(package_path)
            self.res['result_message'].append(msg)
            return self.res

        cmd_str = "cd {};make".format(end_path)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='60')
        print(output)
        print(msg)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = '{} build [{}] failed in [{}]'.format(tmp_package, cmd_str, end_path)
            self.res['result_message'].append(msg)
            return self.res

        self.res['case_result'] = "PASS"
        stress_time = 1800
        timeout =  int(stress_time * 1.1)
        cmd_str = "cd {};./gpu_burn -tc {} 2>&1 |tail".format(end_path, stress_time)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout=timeout)
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'run CMD [{}] failed'.format(cmd_str)
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        if not output:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'run CMD [{}] result is None'.format(cmd_str)
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        output = output.splitlines()

        for akey in gpu_list:
            gpu_index = akey.replace("GPU", "")
            tmp_res = None
            for aline in output:
                aline = aline.strip()
                alist = aline.split()
                if len(alist) == 3 and alist[0] == "GPU" and alist[1] == "{}:".format(gpu_index):
                    tmp_res = alist[2]
            if not tmp_res:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result is None'.format(akey)
                print(msg)
                self.res['result_message'].append(msg)
                continue

            if tmp_res != self.res['baseline']:
                self.res['value_from_collected'] = tmp_res
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result [{}] is not {}'.format(akey, tmp_res, self.res['baseline'])
                print(msg)
                self.res['result_message'].append(msg)
                continue
        return self.res

    def gpu_long_burn(self, **kwargs):
        self.init_res('NV_GPU_BURN_Long_Stress')
        self.res['baseline'] = 'OK'
        self.res['value_from_collected'] = 'OK'
        tmp_package = 'gpu_burn'
        ret, self.RUN_DIR, msg = self.path_api.get_path("RUN_DIR")
        tmp_run_dir = os.path.join(self.RUN_DIR, tmp_package)
        cmd_str = "mkdir -p {}".format(tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')

        unit_info = self.get_gpu.get_gpu()
        if not unit_info:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        if "hw_detail" not in unit_info.keys():
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        print(unit_info["hw_detail"])
        if not unit_info["hw_detail"]:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = 'Get GPU info CMD failed'
            print(msg)
            self.res['result_message'].append(msg)
            return self.res

        gpu_list = unit_info["hw_detail"].keys()

        ret, package_path, msg = self.path_api.get_path("FILE_gpu_burn")
        if not os.path.isfile(package_path):
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100001
            self.res['case_result'] = "FAIL"
            msg = '{} file [{}] not found'.format(tmp_package, package_path)
            self.res['result_message'].append(msg)
            return self.res
        tar_name = os.path.basename(package_path)
        tar_dir = tar_name.replace('.tgz', '')

        cmd_str = "cp -p {} {}/".format(package_path, tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='5')
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100002
            self.res['case_result'] = "FAIL"
            msg = 'RUN CMD [{}] failed'.format(cmd_str)
            self.res['result_message'].append(msg)
            return self.res

        cmd_str = "cd {};tar -xzf {}".format(tmp_run_dir, tar_name)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='60')
        print(output)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100003
            self.res['case_result'] = "FAIL"
            msg = 'RUN CMD [{}] failed'.format(cmd_str)
            self.res['result_message'].append(msg)
            return self.res

        end_path = os.path.join(tmp_run_dir, tar_dir)
        if not os.path.isdir(end_path):
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'memG80 run dir [{}] not found'.format(package_path)
            self.res['result_message'].append(msg)
            return self.res

        cmd_str = "cd {};make".format(end_path)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout='60')
        print(output)
        print(msg)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = '{} build [{}] failed in [{}]'.format(tmp_package, cmd_str, end_path)
            self.res['result_message'].append(msg)
            return self.res

        self.res['case_result'] = "PASS"
        stress_time = 1800
        timeout =  int(stress_time * 1.1)
        cmd_str = "cd {};./gpu_burn -tc {} 2>&1 |tail".format(end_path, stress_time)
        ret, output, msg = self.run_api.shell_run(cmd_str, timeout=timeout)
        print(output)
        print(msg)
        if ret != 0:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'run CMD [{}] failed'.format(cmd_str)
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        if not output:
            self.res['value_from_collected'] = None
            self.res['result_code'] = 100004
            self.res['case_result'] = "FAIL"
            msg = 'run CMD [{}] result is None'.format(cmd_str)
            print(msg)
            self.res['result_message'].append(msg)
            return self.res
        output = output.splitlines()

        for akey in gpu_list:
            gpu_index = akey.replace("GPU", "")
            tmp_res = None
            for aline in output:
                aline = aline.strip()
                alist = aline.split()
                if len(alist) == 3 and alist[0] == "GPU" and alist[1] == "{}:".format(gpu_index):
                    tmp_res = alist[2]
            if not tmp_res:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result is None'.format(akey)
                print(msg)
                self.res['result_message'].append(msg)
                continue

            if tmp_res != self.res['baseline']:
                self.res['value_from_collected'] = tmp_res
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result [{}] is not {}'.format(akey, tmp_res, self.res['baseline'])
                print(msg)
                self.res['result_message'].append(msg)
                continue
        return self.res

    def fieldiag(self, **kwargs):
        print(kwargs)
        self.init_res('NV_GPU_fieldiag_Stress')
        self.res['value_from_collected'] = 'PASS'
        self.res['result_code'] = 0
        self.res['case_result'] = "PASS"
        self.res['baseline'] = 'PASS'
        if 'after_boot' in kwargs:
            after_boot = kwargs['after_boot']
        else:
            after_boot = 0
        print("####after_boot", after_boot)
        logname = os.path.join(self.LOG_DIR, 'fieldiag.log')
        tmp_package = 'fieldiag'
        ret, self.RUN_DIR, msg = self.path_api.get_path("RUN_DIR")
        tmp_run_dir = os.path.join(self.RUN_DIR, tmp_package)
        cmd_str = "mkdir -p {}".format(tmp_run_dir)
        ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')

        phase_state = None
        if after_boot == 0:
            cmd_str = "echo > {}".format(logname)
            ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')
        else:
            if not os.path.isfile(logname):
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100001
                self.res['case_result'] = "FAIL"
                msg = 'fieldiag phase file [{}] not exist'.format(logname)
                self.res['result_message'].append(msg)
                return self.res
        if os.path.isfile(logname):
            with open(logname) as f:
                for aline in f:
                    aline = aline.strip()
                    alist = aline.split()
                    if len(alist) == 2 and alist[0] == "fd_stress_phase":
                        phase_state = alist[1]
        print("####phase_state", phase_state)
        self.res['value_from_collected'] = None
        ret, bl_file, msg = self.path_api.get_path("blacklist-nv")
        tar_bl = os.path.join('/etc/modprobe.d/', os.path.basename(bl_file))
        if not os.path.isfile(logname) or not phase_state:
            cmd_str = "cp -p {} /etc/modprobe.d/".format(bl_file)
            ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')
            with open(logname, 'a') as f:
                f.write("fd_stress_phase P1\n")

            print('start power cycle...')
            time.sleep(random.randint(1, 60))
            ret, output, msg = self.run_api.shell_run('ipmitool power cycle', split_flag=True, timeout='30')
            time.sleep(60)

        if phase_state == "P1":
            ret, package_path, msg = self.path_api.get_path("FILE_FD_H")
            if not os.path.isfile(package_path):
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100001
                self.res['case_result'] = "FAIL"
                msg = '{} file [{}] not found'.format(tmp_package, package_path)
                self.res['result_message'].append(msg)
                return self.res
            tar_name = os.path.basename(package_path)
            tar_dir = '629-24287-XXXX-FLD-42658'

            cmd_str = "cp -p {} {}/".format(package_path, tmp_run_dir)
            ret, output, msg = self.run_api.shell_run(cmd_str, timeout='300')
            print(output)
            if ret != 0:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100002
                self.res['case_result'] = "FAIL"
                msg = 'RUN CMD [{}] failed'.format(cmd_str)
                self.res['result_message'].append(msg)
                return self.res

            cmd_str = "cd {};tar -xzf {}".format(tmp_run_dir, tar_name)
            ret, output, msg = self.run_api.shell_run(cmd_str, timeout='300')
            print(output)
            if ret != 0:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100003
                self.res['case_result'] = "FAIL"
                msg = 'RUN CMD [{}] failed'.format(cmd_str)
                self.res['result_message'].append(msg)
                return self.res

            end_path = os.path.join(tmp_run_dir, tar_dir)
            if not os.path.isdir(end_path):
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = ' run dir [{}] not found'.format(package_path)
                self.res['result_message'].append(msg)
                return self.res

            cmd_str = "cd {};./fieldiag.sh --no_bmc --level2".format(end_path)
            ret, output, msg = self.run_api.shell_run(cmd_str, timeout=18000)
            print(output)
            if ret != 0:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'run CMD [{}] failed'.format(cmd_str)
                print(msg)
                self.res['result_message'].append(msg)
                return self.res
            if not output:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'run CMD [{}] result is None'.format(cmd_str)
                print(msg)
                self.res['result_message'].append(msg)
                return self.res
            output = output.splitlines()
            tmp_res = None
            for aline in output:
                aline = aline.strip()
                alist = aline.split()
                if len(alist) == 3 and alist[0] == "Final" and alist[1] == 'Result:':
                    tmp_res = alist[2]
            if not tmp_res:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result is None'.format(tmp_package)
                print(msg)
                self.res['result_message'].append(msg)
                return self.res

            self.res['value_from_collected'] = tmp_res
            if tmp_res != self.res['baseline']:
                self.res['result_code'] = 100004
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result [{}] is not [{}]'.format(tmp_package, tmp_res, self.res['baseline'])
                print(msg)
                self.res['result_message'].append(msg)
                return self.res

            with open(logname, 'a') as f:
                f.write("fd_stress_phase P2\n")
                f.write("fd_result {}\n".format(tmp_res))

            cmd_str = 'mv {} {}_bak'.format(tar_bl, tar_bl)
            ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')
            print('start power cycle...')
            time.sleep(random.randint(1, 60))
            ret, output, msg = self.run_api.shell_run('ipmitool power cycle', split_flag=True, timeout='5')
            time.sleep(60)

        if phase_state == "P2":
            tmp_res = None
            with open(logname) as f:
                for aline in f:
                    aline = aline.strip()
                    alist = aline.split()
                    if len(alist) == 2 and alist[0] == "fd_result":
                        tmp_res = alist[1]

            print("fd test result: ", tmp_res)

            cmd_str = "mv {} {}_bak".format(logname, logname)
            ret, output, msg = self.run_api.shell_run(cmd_str, split_flag=True, timeout='5')
            if not tmp_res:
                self.res['value_from_collected'] = None
                self.res['result_code'] = 100005
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result [{}] is Nonr'.format(tmp_package, tmp_res)
                print(msg)
                self.res['result_message'].append(msg)
                return self.res
            self.res['value_from_collected'] = tmp_res
            if tmp_res != self.res['baseline']:
                self.res['result_code'] = 100006
                self.res['case_result'] = "FAIL"
                msg = 'GPU [{}] test result [{}] is not [{}]'.format(tmp_package, tmp_res, self.res['baseline'])
                print(msg)
                self.res['result_message'].append(msg)
                return self.res

        return self.res


    def init_res(self, case_name):
        self.res = {
            "case_name": case_name,
            "ip": "",
            "sn": self.get_fru.fru['Serial Number'],
            "matric_name": case_name,
            "job_id": "",
            "start_time": "",
            "finish_time": "",
            "duration_time": "",
            "case_result": "PASS",
            "result_code": 0,
            "exec_result": 'Finished',
            "value_from_collected": "",
            "baseline": "PASS",
            "baseline_detail": "",
            "result_detail": "",
            "fault_hardwares": "",
            "stress_detail": "",
            "result_message": [],
            "logpath": ""
        }

if __name__ == '__main__':
    test = gpu_stress()
    #print(test.dcgm_mem())
    print(test.fieldiag(after_boot=1))

