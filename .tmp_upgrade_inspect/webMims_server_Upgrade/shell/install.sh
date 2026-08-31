#!/bin/bash

cur_dir=$(cd "$(dirname "$0")"; pwd)
echo ${cur_dir}

tmp_dir=$cur_dir/..
if [ $# -eq 1 ];then
    tmp_dir=$1	
fi
#配置项前提，可以配置程序的目录.
acd_dir="/cloud/biliver"
saas_dir="/cloud/service/services"           #MMS-Manager.sh软连接地址       
programs_dir="/cloud/biliver/Programs"
#安装包名称
tag_name="webMims_server.tar.gz"
#MSS管理服务名称
mgrsvr_name="WEBMIMS-Manager"
#MSS管理脚本名称
mgrshell_name="WEBMIMS-Manager.sh"
#MSS拷贝文件夹
fromsvr_name="webMims_server"
#MSS安装文件夹
inssvr_name="webMims_server"
#日志标识
log_sign="install_webMims"
#日志文件名称
LOG_FILE="./install_webMims.log"
#####################################
function check_dir() {
	local ls_ret=`ls -l $acd_dir/${1} | grep ${1}0`
	local ret_dir=$programs_dir/${1}1
	if [ -z "$ls_ret" ];then
		ret_dir=$programs_dir/${1}0
	fi
	
	rm -rf $ret_dir
	echo $ret_dir
	return 0
}
server_dir=`check_dir $inssvr_name`

SHOW_CONSOLE=Y

tar_gz_file_source=(
	"$tmp_dir/$tag_name"
)

server_file_source=(
	"$tmp_dir/$fromsvr_name/$fromsvr_name/*"
)
server_file_dest=(
	"$server_dir"
)

mk_dir=(
	"$acd_dir"
	"$programs_dir"
	"$server_dir"
	"$saas_dir"
)	   
	   
						
#参数1 文件名
#参数2..n message
function log_info() {
	if [ $# -lt 2 ];then
		return
	fi

	local log_file=$1
	shift 1
	echo "$(date +"%F %T") [INFO] $*" >> $log_file
	[ "X$SHOW_CONSOLE" == "XY" ] && echo "$(date +"%F %T") [INFO] $*"
}

#参数1 文件名
#参数2..n message
function log_error() {
	if [ $# -lt 2 ];then
		return
	fi
	
	local log_file=$1
	shift 1
	echo "$(date +"%F %T") [ERROR] $*" >> $log_file
	[ "X$SHOW_CONSOLE" == "XY" ] && echo "$(date +"%F %T") [ERROR] $*"
}

function check_status() {
	ret=$1
	shift 1
	if [ $ret -ne 0 ];then
		log_error $LOG_FILE "[$log_sign]" $* " Failed"
		exit 1
	else
		log_info $LOG_FILE "[$log_sign]" $* " Success"
	fi
}

#递归解压所有的tar.gz.
function extract_tar_gz() {
	local src_file=$1
	local dest_dir=${src_file/\.tar\.gz/}
	rm $dest_dir -rf
	mkdir $dest_dir
	tar -xf $src_file -C $dest_dir
	
	local tar_gz=(`find $dest_dir/ -name '*.tar.gz'`)
	local tar_gz_count=${#tar_gz[@]} 
	if [ $tar_gz_count -eq 0 ]; then
		return 0
	fi	
	
	local i=0
	for((i=0;i<tar_gz_count;i++))
	do
		extract_tar_gz ${tar_gz[$i]}
	done
}

#加服务.
function add_service() {
	local src_sh=$1
	local svr_name=$2
	local svr_file=/etc/init.d/$svr_name
	
	#软连接.
	rm -rf $svr_file
	ln -s $src_sh $svr_file
	chmod +x $svr_file
	
	#加服务.
	chkconfig --add $svr_name
	chkconfig $svr_name on
}

function add_service_new() {
	local src_file=$1
	local svr_name=$2
	local dst_file=/etc/systemd/system/$svr_name
	
	#软连接.
	rm -rf $dst_file
	cp -rf $src_file $dst_file
	
	#加服务.
	systemctl enable $svr_name
}

#删除服务.
function del_service() {
	local svr_name=$1
	local svr_file=/etc/init.d/$svr_name

	#停止服务.
	service $svr_name stop >> $LOG_FILE 2>&1
	
	#删除服务.
	chkconfig $svr_name off
	chkconfig --del $svr_name
	
	#删除文件.
	rm -rf $svr_file
}

#解压压缩包和准备目录.
function prepare_install(){
	log_info $LOG_FILE "[ims_prepare_dir] begin"
	
	#创建目录.
	for i in ${!mk_dir[@]}
	do
		log_info $LOG_FILE "[ims_prepare_dir] create dir ${mk_dir[$i]}"
		mkdir -p ${mk_dir[$i]}
		[ $? -eq 0 ] || return 1
	done
	#解压压缩包.
	for i in ${!tar_gz_file_source[@]}
	do
		extract_tar_gz ${tar_gz_file_source[$i]}
	done
	
	log_info $LOG_FILE "[ims_prepare_dir] end"
}

#安装accout.
function install_server(){
	log_info $LOG_FILE "[$log_sign] begin"
	
	#拷贝文件.
	for i in ${!server_file_source[@]}
	do
		log_info $LOG_FILE "[$log_sign] cp ${server_file_source[$i]} to ${server_file_dest[$i]}"
		cp -rf ${server_file_source[$i]} ${server_file_dest[$i]}
		[ $? -eq 0 ] || return 1
	done
	
	#改变权限.
	chmod +x $server_dir/bin/*
	chmod +x $server_dir/conf/*
	chmod +x $server_dir/data/*
	chmod +x $server_dir/shell/*
	
	#创建软连接.
	rm -rf $acd_dir/$inssvr_name 
	ln -s $server_dir $acd_dir/$inssvr_name
	rm -rf $saas_dir/$mgrsvr_name
	ln -s $acd_dir/$inssvr_name/shell/$mgrshell_name $saas_dir/$mgrsvr_name
		
	#加服务.
#	add_service $acd_dir/$inssvr_name/shell/$mgrshell_name $mgrsvr_name
	add_service_new $acd_dir/$inssvr_name/shell/$mgrsvr_name.service $mgrsvr_name.service
	
	#重启服务
#	$acd_dir/$inssvr_name/shell/$mgrshell_name restart
	systemctl start $mgrsvr_name
	
	log_info $LOG_FILE "[$log_sign] end"
}


#############################################################
prepare_install
check_status $? "prepare_install"
install_server
check_status $? "install_server"


