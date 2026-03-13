#!/usr/bin/env python3

import json
from lib.config import Config
from lib.path_api import path_api

class cmd_api(Config):
    def __init__(self):
        super().__init__()
        self.path_api = path_api()
        code, tmp_path, msg = self.path_api.get_path(self.CMD_JSON_NAME)
        self.json_file = tmp_path

        with open(self.json_file, 'r') as f:
            self.json_data = json.load(f)

    def get_cmd(self, name):
        if name in self.json_data:
            cmd_info = self.json_data[name]
        else:
            msg = "{} not in json file [{}]".format(name, self.json_file)
            return 1, None, msg

        if "PATH" not in cmd_info:
            msg = "object [{}] do not have PATH attribute in json file [{}]".format(name, self.json_file)
            return 2, None, msg
        cmd_str = cmd_info["PATH"]

        if "cmd_type" not in cmd_info:
            msg = "object [{}] do not have cmd_type attribute in json file [{}]".format(name, self.json_file)
            return 3, None, msg
        cmd_type = cmd_info["cmd_type"]

        if cmd_type == "file":
            code, file_path, msg = self.path_api.get_path(cmd_str)
            if code != 0:
                msg = "Get object [{}] path FAIL from PATH json file".format(cmd_str)
                return 4, None, msg
            cmd_str = file_path

        if "args" in cmd_info:
            args = cmd_info["args"]
            cmd_str = ' '.join([cmd_str, args]).strip()

        if "TIMEOUT" in cmd_info:
            timeout = cmd_info["TIMEOUT"]
            timeout = self.time_to_sec(timeout)
        else:
            timeout = 5

        msg = "Get object [{}] command [{}] PASS".format(cmd_type, cmd_str)
        return 0, [cmd_str, timeout], msg

if __name__ == '__main__':
    apath = cmd_api()
    print(apath.get_cmd("bash"))
    print(apath.get_cmd("lspci-Dmnvs"))
    print(apath.get_cmd("nvme-list"))
