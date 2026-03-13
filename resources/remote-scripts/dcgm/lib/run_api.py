#!/usr/bin/env python3

import os
import subprocess
from lib.config import Config


class run_api(Config):
    def __init__(self):
        super().__init__()

    def read_file(self, filename):
        read_flag = 1
        if os.path.exists(filename):
            try:
                with open(filename, 'r', encoding='utf-8') as f:
                    file_content = f.readlines()
                    msg = "file [${}] read successfully".format(filename)
            except Exception as e:
                print(e)
                file_content = None
                msg = "file [${}]  read error".format(filename)
                read_flag = 0
        else:
            file_content = None
            msg = "file [${}] not exist".format(filename)
            read_flag = 0

        return read_flag, file_content, msg

    def shell_run(self, cmd, timeout=None, fail_exit=True, split_flag=False):
        if timeout:
            tmout_sec = self.time_to_sec(timeout)
            if not tmout_sec:
                return 1, None, "timeout [{}] is INVALID".format(timeout)
        else:
            tmout_sec = 5

        print('Start to run CMD: {}'.format(cmd))
        ret, output, msg = self.run_cmd(cmd, timeout=tmout_sec)
        if split_flag:
            if output is None:
                output = []
            else:
                output = output.splitlines()


        return ret, output, msg

    def run_cmd(self, cmd, timeout=None):
        try:
            run_flag = 0
            run_msg = ""
            try:
                with subprocess.Popen(cmd, shell=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, universal_newlines=True) as p:
                    try:
                        stdout, stderr = p.communicate(timeout=timeout)
                    except subprocess.TimeoutExpired:
                        run_flag = 1
                        run_msg = "run cmd [{}] Time out".format(cmd)
                        print(stdout)
                        print(stderr)
                    except:
                        p.kill()
                        p.wait()
                        run_flag = 2
                        run_msg = "run cmd [{}] FAILED".format(cmd)
                        print(stdout)
                        print(stderr)
                    retcode = p.poll()
                    if retcode:
                        run_flag = retcode
                        run_msg = "run cmd [{}] FAILED".format(cmd)
                    if run_flag == 0:
                        run_res = subprocess.CompletedProcess(p.args, retcode, stdout, stderr).stdout
                    else:
                        run_res = None
            except  subprocess.CalledProcessError as e:
                run_res = e.output
                run_msg = "run cmd [{}] FAILED".format(cmd)
                run_flag = e.returncode
            if run_res:
                if run_res[-1] == '\n':
                    run_res = run_res[:-1]
            print(run_res)
            if run_msg:
                print("ERROR:", run_msg)
            return run_flag, run_res, run_msg
        except subprocess.TimeoutExpired:
            print("ERROR:", "run cmd [{}] Time out".format(cmd))
            return 3, None, "run cmd [{}] Time out".format(cmd)
        except BaseException as e:
            run_msg = "run cmd [{}] ERROR. errorinfo: {}".format(cmd, e.__str__())
            print("ERROR:", run_msg)
            return 4, None, run_msg


if __name__ == '__main__':
    test = run_api()
    print(test.shell_run('ls'))

