# CDN Control Panel

- **官方网站：** [cluckcdn.buzz](https://cluckcdn.buzz)
- **文档（繁体中文）：** [cluckcdn.buzz/docs](https://cluckcdn.buzz/docs/)
- **语言：** [English](README.md) | 简体中文

> [!NOTE]
> 将控制中心部署在独立服务器上，以确保与所有 CDN 节点正常通信。推荐使用 Ubuntu 或 Debian 服务器（CentOS 同样可用）。项目仍处于测试阶段，欢迎反馈问题。

## 1. 克隆仓库

安装 Go 后克隆仓库：

```bash
git clone https://github.com/skoqaq/cdn-control-panel.git
cd cdn-control-panel
```

## 2. 运行面板

### 下载预编译文件

在 Releases 页面下载对应的二进制可执行文件后运行：

```bash
wget <release-binary-url>
rm -rf *.go
chmod 775 <binary-name>
./<binary-name>
```

### 从源码编译

编译二进制文件，并按需通过环境变量覆盖监听地址与会话密钥：

```bash
go build .
rm -rf *.go
chmod 775 cdn-control-panel
# 可选环境变量配置
export CDN_LISTEN_ADDR=":8080"
export CDN_SESSION_SECRET="replace-with-random-secret"
./cdn-control-panel
```

## 3. 修改配置

### 节点通信（`/static/config.yaml`）

修改 `textToken` 作为节点间通信密钥。不要修改占位符 `{ctrlServer}`。

```yaml
control: {ctrlServer}
token: textToken
```

### 管理员与节点列表（`/config.json`）

修改管理员用户名和密码，并按需添加管理员或 CDN 节点：

```json
{
    "admin": {
        "cluckbird": "123456",
        "Test": "123456"
    },
    "node": [
        {
            "ip": "192.168.48.138",
            "name": "TestNode"
        }
    ]
}
```

### 虚拟主机（`vhost.json`）

不建议手动修改此文件，请在 Web 管理面板中配置虚拟主机。

```json
[
    {
        "host": "testnode.com",
        "name": "TestWebSite",
        "proto": "https",
        "source": "172.217.31.227",
        "source_host": "www.google.com.hk",
        "text": "Test",
        "tls": false
    },
    {
        "host": "192.168.48.138",
        "key": "/node/tls/192.168.48.138.key",
        "name": "Test",
        "pen": "/node/tls/192.168.48.138.pen",
        "proto": "https",
        "source": "172.217.31.227",
        "source_host": "www.google.com.hk",
        "text": "Test",
        "tls": true
    }
]
```

## 4. 使用 Web 管理面板

> [!NOTE]
> Web 界面暂不支持英文。

![管理面板仪表盘截图](https://ci.cncn3.cn/0cde5a1ad3cec0ad54ad9100fc22786b.png)
![管理面板配置页面截图](https://ci.cncn3.cn/c2ab373ce3b7d57da3d8109d85460349.png)

### 错误页面

![自定义错误页面截图](https://ci.cncn3.cn/9738cba86de009a32dba739516a453ad.png)

## 致谢

基于 Go 与 Gin 构建的轻量级多节点 CDN 管理面板。
