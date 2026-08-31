#!/bin/bash
#####################################################################
# 服务路径
SERVER_PATH=bin
#服务名称
SVR_NAME="webMims_main"
#####################################################################
cd $(dirname $0)/..
WORK_PATH=$(pwd)
echo ${WORK_PATH}
cd ${WORK_PATH}/$SERVER_PATH
nohup ./$SVR_NAME &