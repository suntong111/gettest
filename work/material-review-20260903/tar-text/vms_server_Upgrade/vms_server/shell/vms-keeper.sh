#!/bin/bash
############################ variants  ###############################
# 获得目录
cd $(dirname $0)
WORK_PATH=$(pwd)
#变量初始化
SRV_NAME=vms_main
#############################   main  ################################
while true; do
	PIDS=`ps -ef | grep $SRV_NAME | grep -v 'grep'`
	if [ -z "$PIDS" ]; then
		echo "start faceService"
		nohup /bin/sh ${WORK_PATH}/start.sh >/dev/null 2>&1 &
	fi
	sleep 3
done
