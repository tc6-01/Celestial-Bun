
### 石墨文件大小变更触发容量计算

1. 明确是通过 consumer + kafka 生产者 完成这一步骤

2. 资源初始化: uber fx 依赖注入框架,可以直接将需要的依赖直接new好,放进option里,自动排序拓扑顺序

fx.new 执行所有的opt.apply方法,即将其进行统一管理

3. DocAnalyseComponent ,  UpdateSubscriptionComponent 两个component来进行分析文档的大小变化对于容量的计算影响

文档相关变化处理,Producer(通过Cron来发送Kafka消息) & Consumer(创建订阅关系)
pkg/cmd/docperception/doc_perception_worker.go:16


Q1 : 这里比较奇怪的一个点是为什么消息要通过定时任务来发送?

初始化的时候fileService是通过fileGrpc来实现的
grpc初始化的时候创建了grpc client

获取本地缓存


### 全量分析文档
