# Map 预分配性能测试

## 如何使用

### 1. 运行程序查看实时内存和 GC 监控

```bash
cd /Users/roubaojiasudu/Desktop/code/test
go run main.go
```

程序会：
- 启动 pprof HTTP 服务器在 `http://localhost:6060`
- 实时打印内存状态和 GC 信息
- 对比两种做法的性能差异

### 2. 查看 pprof 分析

在程序运行时，打开另一个终端：

#### 查看内存分配（堆）
```bash
# 查看 alloc_space (累积分配)
go tool pprof http://localhost:6060/debug/pprof/heap

# 或使用浏览器可视化
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/heap
```

#### 查看 inuse_space (当前使用)
```bash
go tool pprof -alloc_space http://localhost:6060/debug/pprof/heap
go tool pprof -inuse_space http://localhost:6060/debug/pprof/heap
```

#### CPU Profile
```bash
# 采集 30 秒的 CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 可视化
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile?seconds=30
```

#### Goroutine
```bash
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

### 3. 运行 Benchmark 测试

```bash
# 运行所有 benchmark
go test -bench=. -benchmem

# 运行特定 benchmark
go test -bench=BenchmarkMapInLoop -benchmem
go test -bench=BenchmarkMapOutsideLoop -benchmem

# 生成内存 profile
go test -bench=BenchmarkMapInLoop -benchmem -memprofile=mem_in_loop.out
go test -bench=BenchmarkMapOutsideLoop -benchmem -memprofile=mem_outside_loop.out

# 查看 profile
go tool pprof mem_in_loop.out
go tool pprof -http=:8080 mem_in_loop.out

# 对比两个 profile
go tool pprof -base=mem_outside_loop.out mem_in_loop.out
```

### 4. 生成 CPU Profile

```bash
go test -bench=. -cpuprofile=cpu.out
go tool pprof cpu.out
go tool pprof -http=:8080 cpu.out
```

### 5. 查看 GC 追踪

```bash
# 启用 GC 追踪
GODEBUG=gctrace=1 go run main.go

# 更详细的 GC 信息
GODEBUG=gctrace=1,gcpacertrace=1 go run main.go
```

## pprof 常用命令

进入 pprof 交互模式后：

```
(pprof) top          # 查看 top 10 占用
(pprof) top 20       # 查看 top 20
(pprof) list main    # 查看 main 包的代码
(pprof) web          # 生成调用图（需要 graphviz）
(pprof) png          # 生成 PNG 图片
(pprof) pdf          # 生成 PDF
(pprof) traces       # 查看采样追踪
```

## 浏览器可视化

访问这些 URL 查看可视化界面：

- **所有 profile**: http://localhost:6060/debug/pprof/
- **堆内存**: http://localhost:6060/debug/pprof/heap
- **Goroutine**: http://localhost:6060/debug/pprof/goroutine
- **CPU (30秒采样)**: http://localhost:6060/debug/pprof/profile?seconds=30
- **阻塞**: http://localhost:6060/debug/pprof/block
- **互斥锁**: http://localhost:6060/debug/pprof/mutex

## 预期结果

### BenchmarkMapInLoop (错误做法)
- 大量内存分配
- 频繁 GC
- 性能差

### BenchmarkMapOutsideLoop (正确做法)
- 少量内存分配
- GC 次数少
- 性能好

## 性能对比示例

```
BenchmarkMapInLoop-8          100  12345678 ns/op  5000000 B/op  30000 allocs/op
BenchmarkMapOutsideLoop-8    1000   1234567 ns/op   100000 B/op    300 allocs/op
```

优化后：
- 速度提升: ~10倍
- 内存减少: ~50倍
- 分配次数减少: ~100倍

## 安装 graphviz (用于生成可视化图)

```bash
# macOS
brew install graphviz

# Ubuntu
sudo apt-get install graphviz

# CentOS
sudo yum install graphviz
```

