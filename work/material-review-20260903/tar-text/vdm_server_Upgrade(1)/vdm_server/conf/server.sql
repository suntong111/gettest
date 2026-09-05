set names 'utf8';
CREATE DATABASE IF NOT EXISTS `adu` DEFAULT CHARSET utf8mb4;
use adu;

-- ------------------------------------------
-- Table structure for s_adu_phone_info
-- ------------------------------------------
CREATE TABLE IF NOT EXISTS `s_adu_phone_info`(
	`ID`				bigint(20)		NOT NULL	AUTO_INCREMENT,
	`ORG_ID` 			varchar(32)		NOT NULL	COMMENT ' ',
	`DEVICE_CODE`		varchar(32)		NOT NULL 	COMMENT ' ',
	`DEVICE_ID`			varchar(32)		NOT NULL 	COMMENT ' ',
	`PAAS_ID`			varchar(32)		NOT NULL	COMMENT ' ',
	`NAME`				varchar(128)	NOT NULL	COMMENT ' ',
	`NUMBER`			varchar(32)		NOT NULL	COMMENT ' ',
	`PASSWORD`			varchar(32)		NOT NULL	COMMENT ' ',
	`CALL_LEVEL`		tinyint(1)		NOT NULL	COMMENT ' ',
	`PHONE_TYPE`		tinyint(1)		NOT NULL	COMMENT ' ',
	`RECORD_MODE`		tinyint(1)		NOT	NULL	COMMENT ' ',
	`CALL_HOLD`			tinyint(1)		NOT NULL	COMMENT ' ',
	`CALL_TRANSFER`		tinyint(1)		NOT NULL	COMMENT ' ',
	`CALL_TRANSFER_NUMBER`	varchar(32)			NOT NULL	COMMENT ' ',
	`INTERPOSE_LEVEL`	tinyint(1)		NOT NULL	COMMENT ' ',
	`ALTERNATE_NUMBER1`	varchar(32)			NOT NULL	COMMENT ' ',
	`ALTERNATE_NUMBER2`	varchar(32)			NOT NULL	COMMENT ' ',
	`ALTERNATE_NUMBER3`	varchar(32)			NOT NULL	COMMENT ' ',
	`NODISTURB_MODE`	tinyint(1)		NOT NULL	COMMENT ' ',
	`LIMIT_OUTLINE`		tinyint(1)		NOT NULL	COMMENT ' ',
	`CALL_LOCAL_CID`	tinyint(1)		NOT NULL	COMMENT ' ',
	`CALL_EXTEND_CID`	tinyint(1)		NOT NULL	COMMENT ' ',
	`CALL_TANDEM_CID`	tinyint(1)		NOT NULL	COMMENT ' ',
	`LIMIT_CONCESSION_ID`	varchar(64)		NOT NULL	COMMENT ' ',
	`PHONE_MODE`		tinyint(1)		NOT NULL	COMMENT ' ',
	`PHONE_CALL_MODE`	tinyint(1)		NOT NULL	COMMENT ' ',
	PRIMARY KEY (`ID`),
	UNIQUE KEY `DEVICE_CODE_NUMBER` (`DEVICE_CODE`,`NUMBER`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ------------------------------------------
-- Table structure for s_adu_group_info
-- ------------------------------------------
CREATE TABLE IF NOT EXISTS `s_adu_group_info`(
	`ID`				bigint(20)		NOT NULL	AUTO_INCREMENT,
	`GROUP_ID` 			varchar(64)		NOT NULL	COMMENT ' ',
	`NAME`				varchar(128)	NOT NULL 	COMMENT ' ',
	`TYPE`				tinyint(1)		NOT NULL 	COMMENT ' ',
	`USER_ID`			varchar(32)		NOT NULL	COMMENT ' ',
	`PARENT_ID`			varchar(64)		NOT NULL	COMMENT ' ',
	PRIMARY KEY (`ID`),
	UNIQUE KEY `GROUP_ID` (`GROUP_ID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ------------------------------------------
-- Table structure for s_adu_group_member
-- ------------------------------------------
CREATE TABLE IF NOT EXISTS `s_adu_group_member`(
	`ID`				bigint(20)		NOT NULL	AUTO_INCREMENT,
	`MEMBER_ID` 		varchar(64)		NOT NULL	COMMENT ' ',
	`GROUP_ID`			varchar(64)		NOT NULL	COMMENT ' ',
	`DEVICE_CODE`		varchar(32)		NOT NULL 	COMMENT ' ',
	`DEVICE_ID`			varchar(32)		NOT NULL 	COMMENT ' ',
	`SAAS_ID`			varchar(32)		NOT NULL	COMMENT ' ',
	`PAAS_ID`			varchar(32)		NOT NULL	COMMENT ' ',
	PRIMARY KEY (`ID`),
	UNIQUE KEY `MEMBER_ID` (`MEMBER_ID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ------------------------------------------
-- Table structure for s_adu_dispatcher
-- ------------------------------------------
CREATE TABLE IF NOT EXISTS `s_adu_dispatcher`(
	`ID`				bigint(20)		NOT NULL	AUTO_INCREMENT,
	`DIS_ID` 			varchar(64)		NOT NULL	COMMENT '调度台ID',
	`NAME`				varchar(256)	NOT NULL	COMMENT ' ',
	`LEFT`				varchar(32)		NOT NULL 	COMMENT ' ',
	`RIGHT`				varchar(32)		NOT NULL 	COMMENT ' ',
	`TRK_ID`			varchar(64)		NOT NULL	COMMENT ' ',
	`TRANS_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`HOLD_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`MONI_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`GRAB_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`URG_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`REPANS_KEY`		tinyint(1)		NOT NULL	COMMENT ' ',
	`HURUP_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`GROUP_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`MEETING_KEY`		tinyint(1)		NOT NULL	COMMENT ' ',
	`TEAM_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`ATTD_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	`POLL_KEY`			tinyint(1)		NOT NULL	COMMENT ' ',
	PRIMARY KEY (`ID`),
	UNIQUE KEY `DIS_ID` (`DIS_ID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


-- ------------------------------------------
-- Table structure for s_adu_dispatcher
-- ------------------------------------------
CREATE TABLE IF NOT EXISTS `s_adu_recorder`(
	`ID`				bigint(20)		NOT NULL	AUTO_INCREMENT,
	`SERVER_ID` 		varchar(64)		NOT NULL	COMMENT ' ',
	`NAME`				varchar(256)	NOT NULL	COMMENT ' ',
	`IP`				varchar(128)	NOT NULL 	COMMENT ' ',
	`TIME`				TIMESTAMP(3)	NOT NULL 	COMMENT ' ',
	`STATUS`			varchar(32)		NOT NULL	COMMENT ' ',
	PRIMARY KEY (`ID`),
	UNIQUE KEY `SERVER_ID` (`SERVER_ID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ------------------------------------------
-- Table structure for s_adu_record_info
-- ------------------------------------------
CREATE TABLE IF NOT EXISTS `s_adu_record_info`(
	`ID`				bigint(20)		NOT NULL	AUTO_INCREMENT,
	`RECORD_ID` 		varchar(64)		NOT NULL	COMMENT ' ',
	`TYPE`				varchar(32)		NOT NULL	COMMENT ' ',
	`CALL_ID`			varchar(64)		NOT NULL 	COMMENT ' ',
	`CALLER`			varchar(64)		NOT NULL 	COMMENT ' ',
	`CALLEE`			varchar(64)		NOT NULL	COMMENT ' ',
	`SERVER_ID` 		varchar(64)		NOT NULL	COMMENT ' ',
	`PATH` 				varchar(256)	NOT NULL	COMMENT ' ',
	`START_TIME` 		TIMESTAMP		NOT NULL DEFAULT CURRENT_TIMESTAMP 	COMMENT ' ',
	`END_TIME` 			TIMESTAMP		NOT NULL DEFAULT CURRENT_TIMESTAMP 	COMMENT ' ',
	`FILE_SIZE` 		int(4)			NOT NULL	COMMENT ' ',
	`LOCK`				tinyint(1)		NOT NULL	COMMENT ' ',
	`MEMBER`			varchar(1024)	NOT NULL	COMMENT ' ',
	PRIMARY KEY (`ID`, `START_TIME`),
	KEY `RECORD_ID` (`RECORD_ID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
PARTITION BY RANGE(UNIX_TIMESTAMP(START_TIME))(
	PARTITION p20180930 VALUES LESS THAN (UNIX_TIMESTAMP('2018-09-30')),
	PARTITION p20181031 VALUES LESS THAN (UNIX_TIMESTAMP('2018-10-31')),
	PARTITION p20181130 VALUES LESS THAN (UNIX_TIMESTAMP('2018-11-30')),
	PARTITION p20181231 VALUES LESS THAN (UNIX_TIMESTAMP('2018-12-31')),
	PARTITION p20190131 VALUES LESS THAN (UNIX_TIMESTAMP('2019-01-31')),
	PARTITION p20190228 VALUES LESS THAN (UNIX_TIMESTAMP('2019-02-28'))
);

-- ----------------------------
-- Procedure structure for `s_adu_create_partition_month`
-- ----------------------------
DROP PROCEDURE IF EXISTS `s_adu_create_partition_month`;
DELIMITER ;;
CREATE PROCEDURE `s_adu_create_partition_month`(tablename varchar(100))
BEGIN
	/*事务回滚，其实放这里没作用，ALTER TABLE是隐式提交，回滚不了*/
	DECLARE EXIT HANDLER FOR SQLEXCEPTION ROLLBACK;
	START TRANSACTION;
	/*到系统表查出这个表的最大分区，得到最大分区的日期。在创建分区的时候，名称就以日期格式存放，方便后面维护*/
	SELECT REPLACE(partition_name,'p','') INTO @P12_Name FROM INFORMATION_SCHEMA.PARTITIONS
	WHERE table_name=tablename ORDER BY partition_ordinal_position DESC LIMIT 1;

	SET @Max_date= DATE(DATE_ADD(@P12_Name+0, INTERVAL 1 MONTH))+0;
	/*修改表，在最大分区的后面增加一个分区，月份范围加1*/
	SET @s1=CONCAT('ALTER TABLE ',tablename,' ADD PARTITION (PARTITION
	p',@Max_date,' VALUES LESS THAN (UNIX_TIMESTAMP(''',DATE(@Max_date),''')))');
	/*输出查看增加分区语句*/
	SELECT @s1;
	PREPARE stmt2 FROM @s1;
	EXECUTE stmt2;
	DEALLOCATE PREPARE stmt2;
	/*提交*/
	COMMIT;
END
;;
DELIMITER ;
-- ----------------------------
-- Event structure for `s_adu_event_month`
-- ----------------------------
DROP EVENT IF EXISTS `s_adu_event_month`;
DELIMITER ;;
CREATE EVENT `s_adu_event_month` 
	ON SCHEDULE 
	EVERY 1 MONTH STARTS '2018-09-30' 
	DO 
begin 
	call s_adu_create_partition_month('s_adu_record_info');
	
end
;;
DELIMITER ;
