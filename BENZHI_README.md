基于 Go 实现的 MedGas 医院中心供氧与负压吸引医疗气体监控平台项目，一款后端服务，完成储罐汇流排切换、调压顺序、流量计量、科室配额与告警升级的实时监控。

MedGas 面向医院中心供氧与负压吸引系统，覆盖楼栋科室命名空间、液氧储罐与汇流排、管段区段归属、阀组切换序列、流量计零点校准、压力监测、护士站告警升级、科室用气配额与切换审计等环节，全部状态通过文件型存储持久化，控制台以 JSON API 对外提供服务。

## 构建与运行

需要 Go 1.23 或更高版本，仓库已 vendor 全部依赖，可离线构建。

```bash
go build -mod=vendor ./...
go test -mod=vendor ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
export MEDGAS_DATA_DIR=./data
export MEDGAS_ADDR=:8080
go run -mod=vendor ./cmd/medgas
```

## Docker 构建

```bash
bash build_benzhi_docker.sh
docker run --rm -p 8080:8080 -e MEDGAS_DATA_DIR=/app/data medgas:latest
```

## 控制台接口

- GET /health
- GET /api/ns/buildings
- POST /api/ns/rooms
- GET /api/ns/lookup
- GET /api/wards
- POST /api/wards
- GET /api/tanks
- POST /api/tanks/reading
- POST /api/manifolds/changeover
- POST /api/manifolds/switchback
- POST /api/pressure/recover
- POST /api/pressure/setpoint
- POST /api/pressure/reading
- POST /api/valves/source-switch
- POST /api/flow/calibrate
- POST /api/flow/samples
- GET /api/flow/totals
- POST /api/tanks/refill
- POST /api/pipes/sections
- POST /api/pipes/segments
- POST /api/pipes/junctions
- GET /api/pipes/trace
- POST /api/pipes/usage
- POST /api/quota/rollover
- POST /api/quota/allocate
- GET /api/quota/wards/{wardID}
- POST /api/alarms/confirm
- POST /api/alarms/{alarmID}/ack
- GET /api/alarms
- GET /api/audit/events
