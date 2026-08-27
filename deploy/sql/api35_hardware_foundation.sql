-- API35：传感器/电池协议接入前的数据基础。
-- 本脚本只保存明确标记的数据来源，不会建立真实硬件连接，也不会发送放电命令。

ALTER TABLE s_mims_detector
  ADD COLUMN manufacturer varchar(128) NULL COMMENT '厂家',
  ADD COLUMN model varchar(128) NULL COMMENT '型号',
  ADD COLUMN protocol varchar(64) NULL COMMENT '采集协议',
  ADD COLUMN host varchar(255) NULL COMMENT '采集地址',
  ADD COLUMN port int NULL COMMENT '采集端口',
  ADD COLUMN slaveId int NULL COMMENT '从站地址',
  ADD COLUMN registerType varchar(32) NULL COMMENT '寄存器类型',
  ADD COLUMN registerAddress int NULL COMMENT '寄存器地址',
  ADD COLUMN functionCode int NULL COMMENT '功能码',
  ADD COLUMN dataType varchar(32) NULL COMMENT '数据类型',
  ADD COLUMN byteOrder varchar(32) NULL COMMENT '字节序',
  ADD COLUMN scaleValue decimal(18,6) NOT NULL DEFAULT 1 COMMENT '倍率',
  ADD COLUMN offsetValue decimal(18,6) NOT NULL DEFAULT 0 COMMENT '偏移',
  ADD COLUMN unit varchar(32) NULL COMMENT '单位',
  ADD COLUMN pollIntervalMs int NOT NULL DEFAULT 5000 COMMENT '轮询周期毫秒',
  ADD COLUMN timeoutMs int NOT NULL DEFAULT 3000 COMMENT '超时毫秒',
  ADD COLUMN quality varchar(32) NOT NULL DEFAULT 'unknown' COMMENT '质量码',
  ADD COLUMN updatedAt datetime NULL COMMENT '最后采集时间',
  ADD COLUMN lastError varchar(512) NULL COMMENT '最后错误',
  ADD COLUMN enabled tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否启用采集',
  ADD COLUMN dataSource varchar(16) NOT NULL DEFAULT 'unknown' COMMENT 'real/mock/unknown';

ALTER TABLE s_mims_battery
  ADD COLUMN manufacturer varchar(128) NULL COMMENT '厂家',
  ADD COLUMN model varchar(128) NULL COMMENT '型号',
  ADD COLUMN protocol varchar(64) NULL COMMENT '协议',
  ADD COLUMN dataSource varchar(16) NOT NULL DEFAULT 'unknown' COMMENT 'real/mock/unknown',
  ADD COLUMN enabled tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否启用真实采集',
  ADD COLUMN lastError varchar(512) NULL COMMENT '最后采集错误';

CREATE TABLE s_mims_battery_status (
  uuid varchar(64) NOT NULL,
  batteryUuid varchar(64) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'unknown',
  dianLiang decimal(10,2) NULL,
  dianYa decimal(10,2) NULL,
  dianLiu decimal(10,2) NULL,
  outV1 decimal(10,2) NULL,
  outV2 decimal(10,2) NULL,
  collectedAt datetime NULL,
  quality varchar(32) NOT NULL DEFAULT 'unknown',
  lastError varchar(512) NULL,
  dataSource varchar(16) NOT NULL DEFAULT 'unknown',
  PRIMARY KEY (uuid),
  UNIQUE KEY uk_battery_status_battery (batteryUuid),
  KEY idx_battery_status_collected (collectedAt)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE s_mims_battery_command (
  requestId varchar(64) NOT NULL,
  batteryUuid varchar(64) NULL,
  deviceUuid varchar(64) NULL,
  commandType varchar(32) NOT NULL,
  state varchar(32) NOT NULL,
  requestedBy varchar(64) NULL,
  approvedBy varchar(64) NULL,
  approvalNo varchar(128) NULL,
  requestedAt datetime NOT NULL,
  sentAt datetime NULL,
  ackedAt datetime NULL,
  finishedAt datetime NULL,
  timeoutAt datetime NULL,
  resultCode varchar(64) NULL,
  resultMessage varchar(512) NULL,
  payloadHash varchar(128) NULL,
  activeBatteryUuid varchar(64) GENERATED ALWAYS AS (
    CASE WHEN state IN ('approved','sending','sent','acked','running') THEN batteryUuid ELSE NULL END
  ) STORED,
  PRIMARY KEY (requestId),
  UNIQUE KEY uk_battery_command_active (activeBatteryUuid),
  KEY idx_battery_command_device_time (deviceUuid,requestedAt),
  KEY idx_battery_command_battery_time (batteryUuid,requestedAt)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- 原3条数据来源无法由现场协议证明：保留主键并明确标记为模拟数据。
UPDATE s_mims_detector SET name='模拟温度1', status='online', value=15.20,
  manufacturer='未提供', model='未提供', protocol='unconfigured', host='192.0.2.11', port=NULL,
  unit='℃', quality='mock', updatedAt=NOW(), lastError='缺少现场传感器协议和设备清单',
  enabled=0, dataSource='mock' WHERE uuid='111';
UPDATE s_mims_detector SET name='模拟温度2', status='online', value=56.30,
  manufacturer='未提供', model='未提供', protocol='unconfigured', host='192.0.2.12', port=NULL,
  unit='℃', quality='mock', updatedAt=NOW(), lastError='缺少现场传感器协议和设备清单',
  enabled=0, dataSource='mock' WHERE uuid='112';
UPDATE s_mims_detector SET name='模拟水浸', status='offline', value=0.00,
  manufacturer='未提供', model='未提供', protocol='unconfigured', host='192.0.2.13', port=NULL,
  unit='', quality='mock', updatedAt=NOW(), lastError='缺少现场传感器协议和设备清单',
  enabled=0, dataSource='mock' WHERE uuid='113';

INSERT INTO s_mims_detector
  (uuid,name,status,value,manufacturer,model,protocol,host,unit,quality,updatedAt,lastError,enabled,dataSource)
VALUES
  ('mock-detector-004','模拟甲烷','online',0.18,'未提供','未提供','unconfigured','192.0.2.14','%LEL','mock',NOW(),'缺少现场传感器协议和设备清单',0,'mock'),
  ('mock-detector-005','模拟一氧化碳','online',8.00,'未提供','未提供','unconfigured','192.0.2.15','ppm','mock',NOW(),'缺少现场传感器协议和设备清单',0,'mock'),
  ('mock-detector-006','模拟粉尘','offline',0.35,'未提供','未提供','unconfigured','192.0.2.16','mg/m³','mock',NOW(),'缺少现场传感器协议和设备清单',0,'mock');

INSERT INTO s_mims_battery
  (uuid,deviceIp,batteryId,batteryIp,batteryPort,batteryType,batteryBps,dischargeCycle,
   manufacturer,model,protocol,dataSource,enabled,lastError)
VALUES
  ('mock-battery-001','192.0.2.21','MOCK-BAT-001','192.0.2.31',8234,'模拟电池',20,30,
   '未提供','未提供','unconfigured','mock',0,'缺少控制器读状态与放电协议'),
  ('mock-battery-002','192.0.2.22','MOCK-BAT-002','192.0.2.32',8234,'模拟电池',20,30,
   '未提供','未提供','unconfigured','mock',0,'缺少控制器读状态与放电协议');

INSERT INTO s_mims_battery_status
  (uuid,batteryUuid,status,dianLiang,dianYa,dianLiu,outV1,outV2,collectedAt,quality,lastError,dataSource)
VALUES
  ('mock-battery-status-001','mock-battery-001','offline',82.00,48.20,0.00,24.10,24.10,NOW(),'mock','模拟展示数据，未连接控制器','mock'),
  ('mock-battery-status-002','mock-battery-002','offline',65.00,47.80,0.00,23.90,23.90,NOW(),'mock','模拟展示数据，未连接控制器','mock');
