#!/usr/bin/env python3

import json
import os
from lib.config import Config

class path_api(Config):
    def __init__(self):
        super().__init__()
        with open(self.PATH_JSON, 'r') as f:
            self.json_data = json.load(f)
        self.res_path = None

    def get_path(self, path_name, mode='absolute'):
        if path_name == "ROOT_PATH":
            if mode == "absolute":
                self.res_path = self.ROOT_PATH
            else:
                self.res_path = ""
            msg = "Get ROOT_PATH successfully"
            print(msg)
            return 0, self.res_path, msg

        if path_name in self.json_data:
            path_info = self.json_data[path_name]
        else:
            msg = "{} not in json file [{}]".format(path_name, self.PATH_JSON)
            return 1, None, msg

        if "PATH" not in path_info:
            msg = "object [{}] do not have PATH attribute in json file [{}]".format(path_name, self.PATH_JSON)
            return 2, None, msg
        tmp_path = path_info["PATH"]

        if "path_type" not in path_info:
            msg = "object [{}] do not have path_type attribute in json file [{}]".format(path_name, self.PATH_JSON)
            return 3, None, msg
        path_type = path_info["path_type"]

        if path_type == "os" or path_type == "absolute":
            msg = "Get PATH [{}] from json file [{}] successfully"
            msg = msg.format(path_name, self.PATH_JSON)
            self.res_path = tmp_path
            print(msg)
            return 0, self.res_path, msg

        if "path_prefix" not in path_info:
            msg = "object [{}] do not have path_prefix attribute in json file [{}]"
            msg = msg.format(path_name, self.PATH_JSON)
            return 4, None, msg
        prefix_name = path_info["path_prefix"]

        print("Get prefix {} PATH".format(prefix_name))
        code, prefix_path, msg = self.get_path(prefix_name, mode=mode)
        if code != 0:
            return 5, None, msg

        self.res_path = os.path.join(self.res_path, tmp_path)

        msg = "Get PATH [{}] from json file [{}] successfully".format(path_name, self.PATH_JSON)
        print(msg)
        return 0, self.res_path, msg


if __name__ == '__main__':
    apath = path_api()
    print(apath.get_path("PATH_JSON"))
