# 用户与借阅接口联调

这套场景用两个读者账号检查注册、登录、昵称、改密、退出和借还书。测试入口使用项目的 `router.Router()`，在 `127.0.0.1:18591` 提供服务。场景会写入测试数据，请使用独立的临时库。

## 在 PowerShell 中复测

从项目根目录运行以下命令。示例使用 Docker Desktop、Go 和 Node.js，数据库镜像为 MySQL 8.4。

```powershell
$env:MYSQL_ROOT_PASSWORD = [guid]::NewGuid().ToString('N')
$db = docker run --rm -d -e MYSQL_ROOT_PASSWORD -e MYSQL_DATABASE=library_test -p 127.0.0.1::3306 --tmpfs /var/lib/mysql mysql:8.4
$env:LIBRARY_TEST_PORT = (docker port $db 3306/tcp).Split(':')[-1]
docker logs -f $db
```

看到 MySQL 在 3306 端口就绪后，按 Ctrl+C 退出日志，在同一窗口运行以下命令。

```powershell
go run -overlay=testdata/apifox/overlay.json ./testdata/apifox
```

服务会创建用户、借阅记录和测试书表。书籍 1 的初始库存为 1，书籍 2 的库存为 0。另开一个终端，从项目根目录运行场景和 Go 测试。

```powershell
npx --yes --package=apifox-cli@2.2.12 apifox run testdata/apifox/library.apifox-cli.json -r cli,html --out-dir "$env:TEMP/library-apifox-reports"
go test -overlay=testdata/apifox/overlay.json ./model ./repository ./service ./handler ./router
```

每轮会生成新的用户名。完整通过后书籍库存会恢复初始值。如果在借阅中途停止，请使用新的临时库复测。结束后在第一个窗口按 Ctrl+C 停止服务，再执行以下命令清理本轮容器。

```powershell
docker stop $db
Remove-Item Env:MYSQL_ROOT_PASSWORD,Env:LIBRARY_TEST_PORT
```

## 与正式服务的区别

`-overlay` 只在测试命令中加入含 `ID` 和 `Stock` 的临时书籍模型。正式的 `model.Book` 合并后，移除这个选项并按正式模型准备测试书。正式入口还需迁移 `model.BorrowRecord` 表。

修改昵称用 `PATCH /library/user/profile`，请求体为 `{"nickname":"茉莉"}`。修改密码用 `PATCH /library/user/password`，请求体为 `{"old_password":"原密码","password":"新密码"}`。两个接口均使用登录返回的 `session_id` Cookie。改密成功后需重新登录。
