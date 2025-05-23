# websocket 房间服务框架sdk

## 主要功能

1. 框架负责ws网络连接，房间维护，数据收发，模块管理，并发控制等逻辑。接受前端请求消息，分派到绑定的消息处理函数进行处理。 提供多种协程管理方式，并且可以以模块维度设置不同的协程管理模式同时运行。 HTTP及WebSocket方式支持json和protobuf两种编码方式。
2. 同时支持了KCP协议，仅支持房间服务功能。因KCP是增加了10 ~ 20%带宽换取30 ~ 40%的加速，而json编码的数据基本比protobuf大50%。因此SDK设计上只支持protobuf编码方式。

## 使用示例

详细使用参考github.com/huangzhongfu/signalling仓库

### 获取sdk启动服务

```go
    sdk := core.GetSDK
    // 设置数据收发日志打印
    sdk.SetRSLog(utils.Enable, utils.Enable)
    // 初始化业务模块
    signalling.InitModule(sdk)
    // 启动服务
    sdk.Run(gatewayAddr)
```

### 模块管理

```go
    // 创建模块注册器
    moduleMgr := core.NewModuleManager(moduleSignalling)

    // 设置并发模式
    moduleMgr.SetConcurrency(ccRoomID)

    // 自定义房间管理对象，实现core.RoomController接口
    moduleHandler := handler.NewModuleHandler(moduleMgr)

    // 注册协议处理函数，由protoc-gen-gme工具自动生成，位于协议目录下*.gme.go文件
    pb.RegisterHelloHandler(moduleMgr, moduleHandler.Hello, core.EnableRecvBodyLog())

    // 注册业务模块到sdk中
    sdk.RegRoomController(moduleMgr, moduleHandler)
    _ = sdk.RegisterModule(moduleMgr)
```

### 新建协程管理方式

#### 协程池

```go
    // 新建协程池并发控制器
    cc := concurrency.NewGoroutinePoolCC()
    // 设置协程池，协程任务分派策略，例子中为UID哈希方式
    cc.SetSelector(concurrency.NewUIDHashSelector())
    // 启动协程池并发控制器
    cc.Start()
```

协程池还可以选择RoomID哈希方式或轮询方式：

```go
    cc.SetSelector(concurrency.NewRoomIDHashSelector())
```

或

```go
    cc.SetSelector(concurrency.NewRoundRobinSelector())
```

#### 纯协程

```go
cc := concurrency.NewPureGoroutineCC()
```

纯协程方式下，每个请求过来会新开一个协程进行处理。

## 环境搭建

### 安装 protoc

* Linux 环境安装:

使用最新版的protoc是3.10.1版本。如有需要，可下载其他[版本](https://github.com/protocolbuffers/protobuf/releases)。

通过命令行方式下载安装：

```bash
mkdir protoc
cd protoc
wget https://github.com/protocolbuffers/protobuf/releases/download/v3.10.1/protoc-3.10.1-linux-x86_64.zip
unzip protoc-3.10.1-linux-x86_64.zip
cp ./bin/protoc /usr/local/bin
cp ./include /usr/local/include/google/protobuf
```

* MacOS环境安装:

使用最新版的protoc是3.10.1版本。如有需要，可下载其他[版本](https://github.com/protocolbuffers/protobuf/releases)。

通过命令行方式下载安装：

```bash
mkdir protoc
cd protoc
wget https://github.com/protocolbuffers/protobuf/releases/download/v3.10.1/protoc-3.10.1-osx-x86_64.zip
unzip protoc-3.10.1-linux-x86_64.zip
cp ./bin/protoc /usr/local/bin
cp ./include /usr/local/include/google/protobuf
```

### 安装 protoc-gen-gofast

```bash
go get github.com/gogo/protobuf/protoc-gen-gofast
```

### 安装 protoc-gen-gme

```bash
go get github.com/huangzhongfu/protoc-gen-gme
```


