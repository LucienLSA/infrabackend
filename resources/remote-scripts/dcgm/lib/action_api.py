#!/usr/bin/env python3

import os, json
import importlib
from lib.config import Config
from lib.path_api import path_api
from multiprocessing import Process, Queue
import traceback
import time

class action_api(Config):
    def __init__(self, after_boot=0):
        super().__init__()
        if after_boot == "1":
            self.after_boot = 1
        else:
            self.after_boot = 0
        self.path_api = path_api()
        code, tmp_path, msg = self.path_api.get_path(self.ACTIONS_JSON_NAME)
        self.json_file = tmp_path

        with open(self.json_file, 'r') as f:
            self.json_data = json.load(f)

    def get_action(self, name):
        if name in self.json_data:
            action_info = self.json_data[name]
        else:
            msg = "{} not in json file [{}]".format(name, self.json_file)
            return 1, None, msg

        tmp_attr = "type"
        if tmp_attr not in action_info:
            msg = "object [{}] do not have {} attribute in json file [{}]".format(name, tmp_attr, self.json_file)
            return 2, None, msg
        cmm_type = action_info[tmp_attr]

        if cmm_type == "built-in":
            case_dir_name = self.BUILT_IN_CASE_DIR_NAME
        elif cmm_type == "shell":
            case_dir_name = self.SHELL_CASE_DIR_NAME
        elif cmm_type == "python":
            case_dir_name = self.PYTHON_CASE_DIR_NAME
        else:
            msg = "object [{}] attribute [{}] value [{}] is INVALID in json file [{}]"
            msg = msg.format(name, tmp_attr, cmm_type, self.json_file)
            return 3, None, msg

        code, tmp_path, msg = self.path_api.get_path(case_dir_name, mode='relative')
        if code != 0:
            msg = "Get object [{}] path FAIL from PATH json file".format(tmp_path)
            return 4, None, msg

        tmp_attr = "class"
        if tmp_attr not in action_info:
            msg = "object [{}] do not have {} attribute in json file [{}]".format(name, tmp_attr, self.json_file)
            return 5, None, msg
        class_name = action_info[tmp_attr]
        mode_path = os.path.join(tmp_path, class_name).replace("/", ".")
        print("mode_path", mode_path)
        mode_name = importlib.import_module(str(mode_path))
        mode = getattr(mode_name, class_name)
        instance = mode()

        tmp_attr = "function"
        if tmp_attr not in action_info:
            msg = "object [{}] do not have {} attribute in json file [{}]".format(name, tmp_attr, self.json_file)
            return 5, None, msg
        func_name = action_info[tmp_attr]

        action = getattr(instance, func_name)

        tmp_attr = "timeout"
        if tmp_attr not in action_info:
            msg = "object [{}] do not have {} attribute in json file [{}]".format(name, tmp_attr, self.json_file)
            return 5, None, msg
        time_str = action_info[tmp_attr]
        timeout = self.time_to_sec(time_str)

        msg = "Get ACTION [{}] from json file [{}] successfully".format(name, self.json_file)
        print(msg)
        return 0, [action, timeout], msg

    def run_action(self, name):
        code, action_list, msg = self.get_action(name)
        if code != 0:
            return 1, None, msg

        action = action_list[0]
        timeout = action_list[1]

        return self.execute_with_timeout(action, timeout, after_boot=self.after_boot)

    def run_func(self, func, args, kwargs, queue):
        try:
            result = func(*args, **kwargs)
            queue.put(result)
        except Exception as e:
            traceback.print_exc()
            queue.put(e)

    def execute_with_timeout(self, func, timeout, *args, **kwargs):
        queue = Queue()
        p = Process(target=self.run_func, args=(func, args, kwargs, queue))
        p.start()
        p.join(timeout)

        ret = 0
        msg = "run successfully"
        if p.is_alive():
            p.terminate()
            p.join()
            ret = 1
            result = None
            msg = "Function exceeded {} seconds".format(timeout)
        else:
            result = queue.get()
            if isinstance(result, Exception):
                ret = 2
                msg = result
                result = None

        return ret, result, msg

if __name__ == '__main__':
    action = action_api()
    print(action.get_action("NV_D2D"))
    print(action.get_action("NV_D2H"))
    print(action.get_action("NV_H2D"))
