基于 Go 实现的无人值守变电站辅助监控系统项目，一款电力站房辅助监控服务，完成站内环境/门禁/视频/消防辅助监控与告警联动管理。

# SubstationAuxMonitor

SubstationAuxMonitor 是无人值守变电站辅助监控系统的电力站房辅助监控服务。系统对站内各分区进行温度、湿度、水浸与烟感遥测，联动门禁开锁与确认、视频跟踪、消防断电与复位，并对环境与消防告警分级、确认、恢复，逐条写入运行记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/server -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/v1/console` 控制台汇总
- `GET /api/v1/env/zones` 环境遥测
- `POST /api/v1/env/sample` 下发环境采样
- `POST /api/v1/smoke` 触发烟感联动
- `POST /api/v1/access/request` 门禁开锁请求
- `POST /api/v1/access/confirm` 门禁确认
- `POST /api/v1/access/manual` 就地开门
- `POST /api/v1/access/auto` 自动关门巡检
- `POST /api/v1/fire/poweroff` 消防断电
- `POST /api/v1/fire/reset` 消防复位
- `POST /api/v1/fire/fault` 注入消防设备故障
- `POST /api/v1/alarm/confirm` 告警双点确认
- `POST /api/v1/alarm/restore` 告警恢复
- `GET /api/v1/record` 运行记录
- `GET /api/v1/record/handles` 记录句柄状态
- `GET /ws/console` 实时事件流
