# CDN Control Panel

- **Official website:** [cluckcdn.buzz](https://cluckcdn.buzz)
- **Documentation (Traditional Chinese):** [cluckcdn.buzz/docs](https://cluckcdn.buzz/docs/)
- **Language:** English | [简体中文](README_CN.md)

> [!NOTE]
> Deploy the control center on a separate server to ensure reliable communication with all CDN nodes. Ubuntu and Debian are recommended (CentOS also works). This project is still in testing, and feedback is welcome.

## 1. Clone the repository

Install Go, then clone the repository:

```bash
git clone https://github.com/skoqaq/cdn-control-panel.git
cd cdn-control-panel
```

## 2. Run the panel

### Download a prebuilt binary

Download the executable from the Releases page, then start it:

```bash
wget <release-binary-url>
rm -rf *.go
chmod 775 <binary-name>
./<binary-name>
```

### Build from source

Build the binary and optionally override environment variables before starting:

```bash
go build .
rm -rf *.go
chmod 775 cdn-control-panel
# Optional environment overrides
export CDN_LISTEN_ADDR=":8080"
export CDN_SESSION_SECRET="replace-with-random-secret"
./cdn-control-panel
```

## 3. Configure the panel

### Node communication (`/static/config.yaml`)

Change `textToken` to a shared token used for communication with other nodes. Do not modify `{ctrlServer}`, which is a placeholder.

```yaml
control: {ctrlServer}
token: textToken
```

### Administrator and node list (`/config.json`)

Update the administrator credentials and add additional administrators or CDN nodes:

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

### Virtual hosts (`vhost.json`)

Avoid editing this file manually. Manage virtual hosts in the web admin panel instead.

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

## 4. Use the web-based admin panel

> [!NOTE]
> The web interface does not support English yet.

![Admin panel dashboard screenshot](https://ci.cncn3.cn/0cde5a1ad3cec0ad54ad9100fc22786b.png)
![Admin panel configuration screenshot](https://ci.cncn3.cn/c2ab373ce3b7d57da3d8109d85460349.png)

### Error page

![Custom error page screenshot](https://ci.cncn3.cn/9738cba86de009a32dba739516a453ad.png)

## Acknowledgments

Built with Go and Gin for lightweight multi-node CDN management.
