#!/bin/bash
#!/bin/bash
#chkconfig: 2345 80 40
#description: webMims server driver

####################################需根据服务配置#########################################
# Base directory
PRG="$0"
while [ -h "$PRG" ]; do
  ls=`ls -ld "$PRG"`
  link=`expr "$ls" : '.*-> \(.*\)$'`
  if expr "$link" : '/.*' > /dev/null; then
    PRG="$link"
  else
    PRG=`dirname "$PRG"`/"$link"
  fi
done
PRGDIR=`dirname "$PRG"`
cd $PRGDIR/..
# Execute directory
INSTALL_PATH=`pwd`
# 服务名称
SERVER_NAME=WEBMIMS-Manager
# SHELL文件夹(绝对路径)
SHELL_PATH=$INSTALL_PATH/shell
# 服务守护脚本名称
MONIT_SHELL=webMims-keeper.sh
# Summary file
SUMMARY_FILE=$INSTALL_PATH/data/version.txt
# 日志文件
LOG_PATH=/log/webMims
LOG_FILE=$LOG_PATH/shell.log
#基础服务进程名称
BASESVR_NAME=webMims_main
# 是否打印屏幕Y/N
SHOW_CONSOLE=N
#####################################################################
function log_info() {
	if [ $# -lt 1 ];then
		return
	fi
	echo "$(date +"%F %T") [INFO] $*" >> $LOG_FILE
	[ $SHOW_CONSOLE == Y ] && echo "$(date +"%F %T") [INFO] $*"
}
function log_error() {
	if [ $# -lt 1 ];then
		return
	fi
	echo "$(date +"%F %T") [ERROR] $*" >> $LOG_FILE
	[ $SHOW_CONSOLE == Y ] && echo "$(date +"%F %T") [INFO] $*"
}
function conf_replace() {
	if [ -n "$2" ]; then
		sed -i '/^ *'"$1"'[= ].*$/c\'"${2//\\/\\\\}" "$3"
	fi
}

SERVICE_LIST=(webMims_main)
SERVICE_NUM=1

# 获取系统服务状态
function getServerStatus() {
	# 检查守护脚本和主进程
	local ret=0
	local keep_exist=$(ps -ef | grep /bin/sh | grep $SHELL_PATH/$MONIT_SHELL | awk '{print $2}')
	if [ -n "$keep_exist" ]; then
		echo "$MONIT_SHELL : running"
	else
		echo "$MONIT_SHELL : stopped"
		ret=$[ret + 1]
	fi
	for i in $(seq 0 $[SERVICE_NUM - 1]); do
		local server_pid=$(ps -ef | grep "${SERVICE_LIST[$i]}" | grep -v "grep" | awk '{print $2}')
		if [ -n "$server_pid" ]; then
			echo "${SERVICE_LIST[$i]} : running"
		else
			echo "${SERVICE_LIST[$i]} : stopped"
			ret=$[ret + 1]
		fi
	done
	return $ret
}

# 启动系统服务
function startServer() {
	# 检查守护脚本和主进程
	local keep_exist=$(ps -ef | grep /bin/sh | grep $SHELL_PATH/$MONIT_SHELL | awk '{print $2}')
	if [ -z "$keep_exist" ]; then
		nohup /bin/sh $SHELL_PATH/$MONIT_SHELL >/dev/null 2>&1 &
	fi
	sleep 3

	# 仅仅0情况才为启动正常
	getServerStatus
	[ $? -eq 0 ] || return 1
	return 0
}

# 停止系统服务
function stopServer(){
	# 杀守护脚本和主进程SIGINT(主进程会捕捉)
	local keep_exist=$(ps -ef | grep /bin/sh | grep $SHELL_PATH/$MONIT_SHELL | awk '{print $2}')
	if [ -n "$keep_exist" ];then
		kill -9 $keep_exist
		log_info "stop $MONIT_SHELL"
	fi
	
	local server_pid=$(ps -ef | grep "${SERVICE_LIST[0]}" | grep -v "grep" | awk '{print $2}')
	if [ -n "$server_pid" ]; then
		pkill -9 -P $server_pid
		kill -9 $server_pid
		log_info "stop ${SERVICE_LIST[0]}"			
	fi
	# 仅仅1情况才为停止正常
	getServerStatus
	[ $? -eq $[2] ] || return 1
	return 0
}

# 获取系统服务信息
function getServerInfo(){
	# 输出服务名称
	echo "name:$SERVER_NAME"

	# 输出服务状态
	getServerStatus
	local stop_count=$?
	if [ $stop_count -eq 0 ]; then
		echo "status:running"
	elif [ $stop_count -eq $[SERVICE_NUM + 1] ]; then
		echo "status:stop"
	else
		local keep_exist=$(ps -ef | grep /bin/sh | grep $SHELL_PATH/$MONIT_SHELL | awk '{print $2}')
		if [ -n "$keep_exist" ]; then
			echo "status:starting"
		else
			echo "status:stop"
		fi
	fi

	echo "interface:eth0 $SERVER_NAME"
	address_ip=`ifconfig | grep -A 1 "bond0" | grep "inet addr" | awk '{print $2}' | awk -F':' '{print $2}'`
	echo "address:$address_ip"
	getMdsBootup
	local server_pid=$(ps -ef | grep $BASESVR_NAME | grep -v 'grep' | awk '{print $2}')
	echo "pid:$server_pid"
	local ver=`sed '/version/!d;s/.*=//' $SUMMARY_FILE | tr -d '\r'`
	echo "version:$ver"
	return 0
}

function getMdsBootup()
{
	local level_2=`chkconfig --list $SERVER_NAME | awk  '{print $4}' | awk -F ':' '{print $2}'`
	local level_3=`chkconfig --list $SERVER_NAME | awk  '{print $5}' | awk -F ':' '{print $2}'`
	local level_4=`chkconfig --list $SERVER_NAME | awk  '{print $6}' | awk -F ':' '{print $2}'`
	local level_5=`chkconfig --list $SERVER_NAME | awk  '{print $7}' | awk -F ':' '{print $2}'`
	if [ "off" = "$level_2" ] || [ "off" = "$level_3" ] || [ "off" = "level_4" ] || [ "off" = "$level_5" ]; then
		echo "startup:false"
		return
	fi
	echo "startup:true"
}

function summary() {
	local ver=`sed '/version/!d;s/.*=//' $SUMMARY_FILE | tr -d '\r'`
	local lstart=$(ps -A -o lstart,args | awk '/bin\/keeper.sh/ {print $1,$2,$3,$4,$5}')
	local stime=$(date -d "$lstart" '+%F %T')
	echo "output:{\"version\": \"$ver\", \"runBeginTime\": \"$stime\"}"
	return 0
}

# 控制开机启动
function ctrlBootup(){
	case $1 in
		"true")
			chkconfig $SERVER_NAME on
			[ $? -eq 0 ] || return 1
		;;
		"false")
			chkconfig $SERVER_NAME off
			[ $? -eq 0 ] || return 1
		;;
		*)
			echo "Usage: $0 {startup true/false}"
			return 1
		;;
	esac
	return 0
}

# 查文件是否齐全
# 守护脚本
if [ ! -f $SHELL_PATH/$MONIT_SHELL ];then
	log_info "monit shell doesn't exist, path=$SHELL_PATH/$MONIT_SHELL"
	exit 1
fi
# 日志目录
if [ ! -d "$LOG_PATH" ]; then
  mkdir -p $LOG_PATH
fi

##### MAIN #####
cd $INSTALL_PATH/shell
case $1 in
	"start")
		startServer
		RETVAL=$?
		;;
	"stop")
		stopServer
		RETVAL=$?
		;;
	"restart")
		stopServer
		[ $? -eq 0 ] || exit 1
		startServer
		RETVAL=$?
		;;
	"info")
		getServerInfo
		RETVAL=$?
		;;
	"status")
		getServerStatus
		RETVAL=$?
		;;
	"summary")
		summary
		RETVAL=$?
		;;
	"modifyServiceConfig")
		modifyServiceConf $2 $3 $4 $5 $6 $7 $8
		RETVAL=$?
		;;
	"install")
		#判断是否存在
		if [ ! -f "$2" ]; then
			echo "the server configuration file(install.conf) is not exists"
			echo "Usage: {install configuration_file_path}"
			log_error "the server configuration file(install.conf) is not exists"
			log_info "Usage: {install configuration_file_path}"
			exit 1
		fi
		stopServer
		#调用脚本完成更新
		sh install.sh $2 >>$LOG_FILE 2>&1
		startServer
		RETVAL=$?
		;;
	"format")
		stopServer
		format >>$LOG_FILE 2>&1
		startServer
		RETVAL=$?
		;;
	"startup")
		ctrlBootup $2
		RETVAL=$?
		;;
	*)
		echo "Usage: $0 {start|stop|restart|status|info|startup true/false}"
		RETVAL=1
		;;
esac
if [ $1 != 'info' ]; then log_info $1 $RETVAL; fi
cd - >/dev/null
exit $RETVAL

