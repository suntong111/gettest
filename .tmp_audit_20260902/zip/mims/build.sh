#!/bin/sh

PWD=$(cd `dirname $0`;pwd)

SERVER=$1
if [ -z "$SERVER" ];then
	SERVER=mims
fi
#编写程序名称
SVR_MAIN=$SERVER"_main"
#文件夹名称
SVR_FOLDER=$SERVER"_server"

EasyGoModule=$PWD/../EasyGo
PKG_GITHUB_PATH=$EasyGoModule/src/github.com
PKG_GOPKG_PATH=$EasyGoModule/src/gopkg.in

HOME=$PWD
cd $PKG_GITHUB_PATH
for pkg in $(ls ./)
do
	echo $pkg;
#	tar -zxf $pkg 2>/dev/null
done

cd $HOME

cd $PKG_GOPKG_PATH
for pkg in $(ls ./)
do
	echo $pkg;
#	tar -zxf $pkg 2>/dev/null
done

cd $HOME
export GOPATH=$PWD:$EasyGoModule

VERSION_FILE=data/version.txt
. ${VERSION_FILE}

echo "begin compile $SVR_MAIN ..."
go build -o ./bin/$SVR_MAIN -ldflags "-s -w -X 'biliver.com/easygo.BuildTime=`date`' -X 'biliver.com/easygo.BuildVersion=${SVN_VER}' " $SVR_FOLDER
if [ $? -ne 0 ]; then
	echo "compile failed"
	exit 1
fi
exit 0

mkdir -p $SVR_FOLDER
cp -fpr bin $SVR_FOLDER/
cp -fpr src/conf $SVR_FOLDER/
cp -fpr $PKG_GITHUB_PATH/view $SVR_FOLDER/conf/
cp -fpr $SVR_FOLDER/conf/server.json $SVR_FOLDER/conf/view/debug/
cp -fpr data $SVR_FOLDER/
#cp -fpr model $SVR_FOLDER/
cp -fpr src/shell $SVR_FOLDER/
mkdir -p $SVR_FOLDER/photos
find . -type d -name ".svn" | xargs rm -fr
tar -zcvf $SVR_FOLDER.tar.gz $SVR_FOLDER
rm -fr $SVR_FOLDER
#删除原来shell文件夹下的东西
mkdir -p shell
#生成最后的安装包
cp -fpr ./install.sh shell/
#cp -fpr ./upgrade/* shell/
tar -zcvf $SVR_FOLDER"_Upgrade".tar.gz shell $SVR_FOLDER.tar.gz
rm -fr shell
rm -fr $SVR_FOLDER.tar.gz


