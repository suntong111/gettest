#!/bin/bash
############################ variants  ###############################
# 获得目录
cd $(dirname $0)
WORK_PATH=$(pwd)
#变量初始化
SRV_NAME=webMims_main
#############################   main  ################################
while true; do
	PIDS=`ps -ef | grep $SRV_NAME | grep -v 'grep'`
	if [ -z "$PIDS" ]; then
		echo "start webMims server"
		killall codec
 		sleep 2
		nohup /bin/sh ${WORK_PATH}/start.sh >/dev/null 2>&1 &
	fi
	
	PIDS=`ps -ef | grep nginx | grep -v 'grep'`
	if [ -z "$PIDS" ]; then
		nohup /usr/local/nginx/sbin/nginx >/dev/null 2>&1 &
	fi
	
	PID=`ps -ef | grep $SRV_NAME | grep -v 'grep' | awk '{print $2}'`
	fdNum=`ls /proc/$PID/fd/ | wc -l`
#	echo "----$fdNum" >> /tmp/livefd
	if [ $fdNum -gt 512 ]; then
		kill -9 $PID
#		echo $fdNum
		echo $fdNum >> /tmp/livefd
	fi
	
	sleep 3
done
