# task144-hypocenter — Benzhi 评测说明

## 业务问题

本服务是一个**地震台网震源定位·定级·震源机制解引擎**。面向省级地震台网中心测震业务岗，在一个 Go 后端计算引擎里维护台网与台站、一维分层速度模型、地震事件与震相到时，按 Geiger 线性化最小二乘法从多台到时反演震源(经纬度/深度/发震时刻)，计算近震震级 ML、体波震级 mb、面波震级 Ms 与矩震级 Mw 并按规则选定主导震级，生成/修订地震速报，由 P 波初动符号网格搜索求震源机制解(断层面解 strike/dip/rake + P/B/T 应力轴)，识别余震序列并拟合 Gutenberg-Richter b 值。进程重启后从权威输入(到时+速度模型+初动+断层几何)重放定位/定级，与持久化结果对账，漂移超阈值则告警待复核而不覆盖人工结果。

主要输入：台网、台站(经纬度/高程/类型/灵敏度)、分层速度模型(各层顶深+vp/vs)、事件(发震时刻/初估震源)、震相到时(P/S 拾取时刻/P 波初动方向/振幅/周期)、断层面积与平均滑移(用于矩震级)、余震序列窗(时间窗/半径/震级下限)。

主要输出：震源定位结果(震中/深度/发震时刻/走时残差RMS/方位角空隙gap/各台残差)、各震级类型多台平均值与主导震级、速报正文与发布状态(自动C序/正式/更正)、震源机制解(断层面解+应力轴+地震矩+矩震级)、余震序列(成员/b 值/序列类型)、对账记录与告警。

## 标准本地命令

```bash
go build ./...        # 编译
go run . --addr=:8080 --db=seismic.db   # 启动服务
go run . --migrate-only                          # 仅建表
go test ./...        # 测试
go run . --smoke-test  # 自检(请求页面+业务API,自行退出)
```

启动后前端页面：`http://localhost:8080/`（覆盖：建网络→建台站→建速度模型→建事件→录到时→定位→定级→速报→机制解→余震序列→对账→综合报告 的真实读写流程）。

## Docker 构建

构建脚本接收两个参数：镜像名、目标架构。

```bash
# linux/amd64
bash ./build_benzhi_docker.sh go-task-benzhi:amd64 linux/amd64
docker run --rm go-task-benzhi:amd64 go version

# linux/arm64
bash ./build_benzhi_docker.sh go-task-benzhi:arm64 linux/arm64
docker run --rm go-task-benzhi:arm64 go version
```

进入容器交互：`docker run -it go-task-benzhi:amd64`

前端经 `//go:embed web` 一并打入二进制（原生 HTML/CSS/JS，无 Node 构建步骤）。镜像内验证页面与业务 API：

```bash
docker run --rm go-task-benzhi:amd64 sh -c 'cd /app && go run . --smoke-test'
```

> `--smoke-test` 实际请求前端页面 `/` 与页面使用的业务 API（建网络→台站→速度模型→事件→到时→定位→定级→速报→机制解→余震序列→重启重放对账），执行后自行退出。amd64 与 arm64 均已在本机构建并运行该 smoke-test 通过。
