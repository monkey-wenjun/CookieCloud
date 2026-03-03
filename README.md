# CookieCloud Server (Go)

使用 Go 语言实现的 [CookieCloud](https://github.com/easychen/CookieCloud) 服务端，用于同步浏览器 Cookie 和 LocalStorage。

> 本项目基于 [easychen/CookieCloud](https://github.com/easychen/CookieCloud) 开发，添加了 Go 语言实现的服务端支持。

## 功能特性

- ✅ 完全兼容原版 CookieCloud 浏览器插件
- ✅ 支持两种加密算法：`legacy` (CryptoJS) 和 `aes-128-cbc-fixed`
- ✅ 支持 gzip 压缩的请求体
- ✅ RESTful API 设计
- ✅ 内置 CORS 支持
- ✅ 文件存储，无需数据库
- ✅ 静态二进制文件，部署简单
- ✅ 自动部署脚本

## API 接口

### 健康检查
```
GET /health
```

### 上传/更新数据
```
POST /update
Content-Type: application/x-www-form-urlencoded 或 application/json

参数:
  - uuid: 用户唯一标识
  - encrypted: 加密后的数据
  - crypto_type: 加密类型 (legacy 或 aes-128-cbc-fixed，默认为 legacy)
```

### 获取数据
```
GET /get/:uuid?password=xxx&crypto_type=legacy
POST /get/:uuid (password 在 body 中)

参数:
  - uuid: 用户唯一标识 (URL 参数)
  - password: 解密密码 (可选，不提供则返回加密数据)
  - crypto_type: 加密类型 (可选，默认为存储时使用的类型)
```

## 加密算法

### Legacy 算法 (默认)
1. 计算 `md5(uuid + "-" + password)`，取前 16 位作为 key
2. 使用 CryptoJS.AES 默认加密（OpenSSL EVP_BytesToKey）

### AES-128-CBC-Fixed 算法
1. 计算 `md5(uuid + "-" + password)`，取前 16 位作为 key
2. 使用 AES-128-CBC 加密，固定 IV 为 16 个 0

## 快速开始

### 本地运行

```bash
# 下载依赖
go mod tidy

# 运行
go run cmd/main.go

# 或使用编译后的二进制
CGO_ENABLED=0 go build -ldflags='-s -w' -o cookiecloud-server cmd/main.go
./cookiecloud-server
```

服务默认运行在 `http://localhost:8888`

### 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| PORT | 8888 | 服务端口 |
| DATA_DIR | ./data | 数据存储目录 |
| API_ROOT | "" | API 根路径 (如 /api) |
| GIN_MODE | release | Gin 运行模式 (debug/release/test) |

## 部署

### 方式一：使用部署脚本 (推荐)

1. 复制部署脚本模板：
```bash
cp deploy-remote.sh.example deploy-remote.sh
```

2. 修改 `deploy-remote.sh` 中的服务器地址：
```bash
SERVER_HOST="root@your-server-ip"
```

3. 运行部署脚本：
```bash
chmod +x deploy-remote.sh
./deploy-remote.sh
```

### 方式二：手动部署

1. 编译：
```bash
go mod tidy
CGO_ENABLED=0 go build -ldflags='-s -w' -o cookiecloud-server cmd/main.go
```

2. 上传到服务器并配置 Systemd 服务

3. 配置 Nginx 反向代理（参考 nginx.conf.example）

## 浏览器插件配置

在 CookieCloud 浏览器插件中设置服务器地址：
```
https://your-domain.com
```

## 项目结构

```
server-go/
├── cmd/
│   └── main.go              # 程序入口
├── internal/
│   ├── crypto/
│   │   └── crypto.go        # AES 加密/解密实现
│   ├── handler/
│   │   └── handler.go       # HTTP 请求处理器
│   └── storage/
│       └── storage.go       # 文件存储实现
├── bin/                     # 编译输出目录
├── deploy-remote.sh.example # 部署脚本模板（需复制修改）
├── nginx.conf.example       # Nginx 配置模板
├── cookiecloud.service      # Systemd 服务文件
├── go.mod
├── go.sum
└── README.md
```

## 与原版的关系

- 服务端 API 完全兼容原版 CookieCloud 浏览器插件
- 加密/解密算法与原版保持一致
- 数据格式与原版兼容

## 许可证

MIT

## 致谢

- [easychen/CookieCloud](https://github.com/easychen/CookieCloud) - 原版项目
