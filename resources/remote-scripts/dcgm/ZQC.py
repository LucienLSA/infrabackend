#!/usr/bin/env python3
import json
import os, sys
import requests
from datetime import datetime
from lib.machine import Machine

file_dir = os.path.dirname(os.path.abspath(__file__))
ROOT_PATH = os.path.abspath(os.path.join(file_dir, ".."))
os.environ['LD_LIBRARY_PATH'] = "/usr/mpi/gcc/openmpi-4.1.7a1/lib:/usr/local/cuda/lib64:$LD_LIBRARY_PATH"
os.environ['CUDA_HOME'] = "/usr/local/cuda"

args = sys.argv

job_id = args[1]
case_name = args[2]
after_boot = args[3]

res = {}

start_time = datetime.now().timestamp()
# 尝试多个网络接口获取IP
ip = ""
for interface in ["bond0", "bond_mgmt", "eth0", "ens33", "enp0s3"]:
    result = os.popen(f"ip a s {interface} | awk '$1 == \"inet\" {{print $2}}' |awk -F/ '{{print $1}}'").read().strip()
    if result:
        ip = result
        break

# 如果无法获取IP，使用默认值
if not ip:
    ip = "172.27.1.64"  # 当前机器的IP

# 尝试获取SN，如果失败则使用默认值
sn = os.popen("ipmitool fru list 0 |awk '$0 ~ /Product Serial/ {print $NF}'").read().strip()
if not sn:
    sn = f"AUTO_{int(start_time)}_{ip.replace('.', '_')}"
iplist = os.path.join(file_dir, "stress_machine.list")

host_flag = 0
tmp_msg=""
if not os.path.isfile(iplist):
    host_flag = 0
    tmp_msg = "iplist {} not found. Stress STOP".format(iplist)
else:
    with open(iplist, 'r') as f:
        for aline in f:
            aline = aline.strip()
            alist = aline.split()
            if alist[0] == ip or alist[1] == sn:
                host_flag = 1

if host_flag == 0:
    res["matric_name"] = case_name
    res["case_result"] = 'FAIL'
    res["result_code"] = '10001'
    res["exec_result"] = "Finished"
    if not tmp_msg:
        tmp_msg = "IP [{}] SN [{}] not found in iplist {}. Stress STOP".format(ip, sn, iplist)
    res["msg"] = [tmp_msg]
else:
    server = Machine(after_boot)
    ret, tmp_res, msg = server.action_api.run_action(case_name)
    print(msg)
    print(tmp_res)
    if type(tmp_res) is dict:
        res = tmp_res
        res['logpath'] = '{}/logs/{}_debug.log'.format(file_dir, case_name)
    else:
        res["matric_name"] = case_name
        res["case_result"] = 'FAIL'
        res["result_code"] = '10002'
        res["exec_result"] = "Finished"
        res["msg"] = msg

finish_time = datetime.now().timestamp()


res["job_id"] = job_id
res["case_name"] = case_name
res["ip"] = ip
res["sn"] = sn
res["start_time"] = start_time
res["finish_time"] = finish_time

print(res)

# 尝试向外部服务报告结果，如果失败则忽略（不影响测试结果）
try:
    url = 'http://10.252.79.15:30099/job/api/v1/job/report'
    header = {'Content-Type': 'application/json'}
    session = requests.Session()
    res_post = session.post(url, headers=header, data=json.dumps(res), timeout=5)
    print(f"外部服务报告成功: {res_post.status_code}")
except Exception as e:
    print(f"外部服务报告失败（忽略）: {e}")
    # 外部服务连接失败不影响测试结果




