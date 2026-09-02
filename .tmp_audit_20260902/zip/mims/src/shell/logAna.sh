#!/bin/bash

file=$1
logLevel=$2
logClass=$3
outFile=$4


echo "$file"
echo "$logLevel"
echo "$logClass"
echo "$outFile"

serviceStartLine=`cat $file | grep "easygo compile time" | tail -n 1 | awk '{print $1,$2}'`
firstLine=`head $file -n 1 | awk '{print $1,$2}'`
endLine=`tail $file -n 1 | awk '{print $1,$2}'`

startLine=""
if [ "$serviceStartLine" = "" ];
then
	startLine=$firstLine
else
	startLine=$serviceStartLine
fi

echo "$startLine"
echo "$endLine"

#echo `sed -n '/$startLine/,/$endLine/p' $file | grep $logLevel`
sed -n "/${startLine}/,/${endLine}/p" $file | grep $logLevel | grep $logClass | grep -v auth_controller > $outFile
