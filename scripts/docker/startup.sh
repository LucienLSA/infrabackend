#!/bin/bash

if [ -z "$MASTER" ]; then
    # 默认值
    export MASTER="0.0.0.0"
fi

supervisord -c /app/supervisor/supervisord.conf