set names 'utf8';
CREATE DATABASE IF NOT EXISTS `biliverdb` DEFAULT CHARSET utf8mb4;
use biliverdb;


SET FOREIGN_KEY_CHECKS=0;

-- ----------------------------
-- Table structure for s_mss_behavior_job
-- ----------------------------
DROP TABLE IF EXISTS `s_mss_behavior_job`;
CREATE TABLE `s_mss_behavior_job` (
	  `uuid` varchar(64) NOT NULL,
	  `channelId` varchar(64) DEFAULT NULL,
	  `jobName` varchar(128) DEFAULT NULL,
	  `jobType` varchar(32) DEFAULT NULL,
	  `pictureUrl` varchar(255) DEFAULT NULL,
	  `areaCoordinate` varchar(255) DEFAULT NULL,
	  `execWeek` varchar(64) DEFAULT NULL,
	  `execTime` varchar(512) DEFAULT NULL,
	  `illegalThreshold` int(10) DEFAULT NULL,
	  `illegalConfirm` int(10) DEFAULT NULL,
	  `enable` int(10) DEFAULT NULL,
	  PRIMARY KEY (`uuid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


-- ----------------------------
-- Table structure for s_mss_task_data
-- ----------------------------
DROP TABLE IF EXISTS `s_mss_task_data`;
CREATE TABLE `s_mss_task_data` (
	  `uuid` varchar(64) NOT NULL,
	  `jobId` varchar(64) DEFAULT NULL COMMENT '任务组别',
	  `startTime` timestamp NULL DEFAULT NULL COMMENT '创建时间',
	  `endTime` datetime DEFAULT NULL,
	  `channelId` varchar(64) DEFAULT NULL COMMENT '设备id',
	  `jobType` varchar(32) DEFAULT NULL,
	  `md5` varchar(64) DEFAULT NULL COMMENT '图片MD5',
	  `preset` int(11) DEFAULT NULL COMMENT '预置位',
	  `status` varchar(32) DEFAULT NULL COMMENT '是否违规 0未确认 1违规 2正常',
	  `confirm` varchar(32) DEFAULT NULL,
	  `placeId` varchar(64) DEFAULT NULL,
	  `content` varchar(255) DEFAULT NULL,
	  `boxes` varchar(1024) DEFAULT NULL,
	  PRIMARY KEY (`uuid`),
	  KEY `sy_job_group` (`jobId`),
	  KEY `sy_device_id` (`channelId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

