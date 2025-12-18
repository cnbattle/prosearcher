#!/bin/bash

SERVER="pro-searcher"
BASE_DIR=$(pwd)
INTERVAL=2

# args passed into cmd
ARGS=""

function start()
{
	if [ "`pgrep -f $SERVER -u $UID`" != "" ];then
		echo "$SERVER already running"
		exit 1
	fi

	# set default
	if [ "$ENV" = "" ]; then
	  ARGS="-c config.yaml"
	else
	  ARGS="-c config.$ENV.yaml"
	fi

    # nohup $BASE_DIR/$SERVER $ARGS &>/dev/null &
	nohup $BASE_DIR/$SERVER $ARGS &>> api.log &

	echo "starting..." &&  sleep $INTERVAL

	# check status
	if [ "`pgrep -f $SERVER -u $UID`" == "" ];then
		echo "$SERVER start failed"
		exit 1
	fi
}

function status() 
{
	if [ "`pgrep -f $SERVER -u $UID`" != "" ];then
		echo $SERVER is running
	else
		echo $SERVER is not running
	fi
}

function stop() 
{
	if [ "`pgrep -f $SERVER -u $UID`" != "" ];then
		kill -9 `pgrep -f $SERVER -u $UID`
	fi

	echo "stopping..." &&  sleep $INTERVAL

	if [ "`pgrep -f $SERVER -u $UID`" != "" ];then
		echo "$SERVER stop failed"
		exit 1
	fi
}

case "$1" in
	'start')
	start
	;;  
	'stop')
	stop
	;;  
	'status')
	status
	;;  
	'restart')
	stop && start
	;;  
	*)  
	echo "usage: $0 {start|stop|restart|status}"
	exit 1
	;;  
esac