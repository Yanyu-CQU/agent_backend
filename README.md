# agent_backend

[WIP] personal agent backend

使用 [CloudWeGo Hertz](https://github.com/cloudwego/hertz) 的 HTTP 回显服务。

`POST /echo` 返回 HTTP 200，响应体逐字节保留原请求体，包括空格、换行和空请求体，响应类型为 `text/plain; charset=utf-8`。

## 本地运行

```sh
go run .
```

默认监听 `127.0.0.1:8080`。可以用环境变量 `ADDR` 指定其他地址或端口。

```sh
curl -i http://127.0.0.1:8080/echo --data-binary '你好，Hertz！'
```

响应正文：`你好，Hertz！`。
