# UDP 数据记录与转发服务 (纯后端版)

本项目是一个高效的 UDP 数据处理系统，完全基于 Go 语言实现，提供数据持久化、规则淘汰和透明转发功能。

## 🛠 技术栈
- **后端**: Golang (UDP 监听, `net/http` REST API 供配置和查看)
- **容器化**: Docker + Docker Compose

## 🚀 启动指南
1. 确保已安装 Docker 和 Docker Compose。
2. 在项目根目录执行：
   ```bash
   docker compose up --build
   ```
3. 等待容器启动完成。

## 🔗 服务地址
- **后端配置 API**: [http://localhost:8207](http://localhost:8207)
  - `GET /api/config` 获取当前配置
  - `POST /api/config` 动态修改配置 (Body: JSON)
  - `GET /api/files` 获取已保存的 UDP 数据文件列表
  - `DELETE /api/files/delete?name=xxx` 删除指定文件
- **UDP 监听端口**:
  - `6011`: 数据接收端口 (接收数据并按 IP 存储，自动分卷，支持 LRU 回收)
  - `6012`: 转发目标注册端口 (向此端口发送数据即注册为 6011 数据的转发目标)

## 🧪 功能验证与使用方法

可用 `nc` (netcat) 或 `curl` 命令工具直接测试：

### 1. 数据记录 (6011 端口)
向 6011 发送数据包，系统将自动记录并分卷：
```bash
echo "Hello from Client A" | nc -u -w1 localhost 6011
```
验证是否保存成功：
```bash
curl http://localhost:8207/api/files
```
### 2. 文件滚动测试 (超过 1M 自动分卷)
默认配置下，单文件限制为 1MB。发送超过 1MB 的 UDP 数据包（分批发送，模仿大数据量）：
```bash
# 连续发送 1.5MB 的随机测试数据到 6011 端口
# 注意：受 MTU 限制，UDP 单个包大小上限约 64KB，这里模拟多次发送以超过 1MB
for i in {1..20}; do head -c 60000 /dev/urandom | nc -u -w1 localhost 6011; done
```
验证是否产生了多个 `.bin` 文件：
```bash
curl http://localhost:8207/api/files
```
如果第一个文件达到 1MB，系统会自动创建第二个文件继续存储。

### 3. 动态修改配置 (表单/接口验证)
什么是动态修改配置？如果您需要动态修改文件分卷限制大小（例如从 1M 修改为 5M），可以调用以下 API：
```bash
curl -X POST http://localhost:8207/api/config \
  -H "Content-Type: application/json" \
  -d '{"udp_6011_port":6011,"udp_6012_port":6012,"max_file_size_mb":5,"max_ip_count":10,"file_prefix":"MYDATA","storage_dir":"recordings","max_files_per_ip":100}'
```

### 4. LRU 淘汰机制
尝试使用模拟脚本从 10 个以上的不同 IP 向 6011 端口发送数据。当超过第 10 个源 IP 接入时，最久未发送数据的 IP 会被自动剔除，保障系统句柄安全。

### 5. 数据转发机制 (6012 端口)
1) 准备一个终端监听任意端口，模拟“接收控制端”：
   ```bash
   nc -u -l 9999
   ```
2) 向 6012 注册您的监听地址：
   ```bash
   echo "register" | nc -u -w1 localhost 6012 -p 9999
   ```
3) 向 6011 发送业务数据：
   ```bash
   echo "This data will be relayed!" | nc -u -w1 localhost 6011
   ```
   此时您应该在接收终端（9999 端口）实时看到转发过来的数据。
