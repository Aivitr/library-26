# 图书馆后端

图书管理、用户登录和借还书共用一个 Gin 服务和同一个 MySQL 数据库。正式入口是根目录的 `main.go`，默认地址为 `http://localhost:8080`。

## 启动

1. 准备 Go 1.27.2 和 MySQL 8。首次联调建议使用新库，可在 DBeaver 中执行下面的建库语句。
2. 在项目根目录将 `.env.example` 复制为 `.env`，填写数据库地址、端口、用户名、密码和库名。也可沿用原图书项目的 `.env`，补上 `BOOK_ADMIN_TOKEN`。进程已有的同名环境变量优先。
3. 在包含 `go.mod` 的目录执行下列命令。启动时 GORM 会迁移 `users`、`books` 和 `borrow_records` 三张表。
4. 访问 `GET /welcome` 检查服务。需要样本时，在 DBeaver 中选中测试库，打开 `books_seed(1).sql`，用 Alt+X 执行完整脚本。

```sql
CREATE DATABASE IF NOT EXISTS library CHARACTER SET utf8mb4;
```

```powershell
# 首次使用时执行复制。已有 .env 时直接编辑该文件。
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
notepad .env
go mod download
go run .
```

现有 `Books` 数据库可沿用 `books.total_count` 和 `books.available_count`。原 Apifox 临时表只有 `id` 和 `stock`，请为新版联调新建空库。若已有其他结构的业务表，先备份并核对字段。程序不会自动转换旧的 `stock` 数据。

## 权限和原接口兼容性

- 图书查询公开，读者只能看上架图书。不带参数的 `GET /books` 仍在 `data` 中返回数组，带条件时返回 `list`、`total`、`page` 和 `page_size`。
- 图书新增、修改、删除沿用原路径，现与管理端查询和上下架共用权限检查。可在服务端设置 `BOOK_ADMIN_TOKEN` 并重启，调用时发送 `Authorization: Bearer <令牌>`。配置值只写令牌本身。配置文件和真实凭据不要提交到 Git。
- 已有管理员账户也可登录后直接使用 `session_id` Cookie。这种方式请移除 Authorization 请求头，显式传入时优先校验令牌。普通注册账号固定为 `user`，不接受自行指定角色。没有管理员账号时，使用上述令牌即可完成图书管理。
- 借阅、归还及账户维护均使用登录会话。Apifox 中保持 Cookie 自动管理，所有请求使用相同主机名。会话存于内存，有效期 2 小时。重启服务或修改密码后重新登录。

## 接口速查

| 模块 | 请求 | 请求体或用途 |
| --- | --- | --- |
| 用户 | POST /library/user/register | `{"username":"reader","password":"请换成自己的密码","nickname":"读者甲"}` |
| 用户 | POST /library/user/login | 使用注册时的 username 和 password，响应设置 Cookie |
| 用户 | POST /library/user/loginOUT | 退出当前会话，路径大小写沿用原项目 |
| 用户 | PATCH /library/user/profile | `{"nickname":"读者乙"}` |
| 用户 | PATCH /library/user/password | `{"old_password":"原密码","password":"新密码"}` |
| 图书 | GET /books?title=三体&author=刘慈欣&available=true&page=1&page_size=10 | 组合搜索 |
| 图书 | GET /books/id/:id | 读者查看详情 |
| 图书 | GET /books/title?title=三体 | 精确书名 |
| 图书 | GET /books/author?author=刘慈欣 | 精确作者 |
| 图书 | GET /books/search?title=三 | 模糊搜索 |
| 管理 | POST /books | `{"title":"示例书","author":"测试作者","isbn":"DEMO-001","total_count":1}` |
| 管理 | PUT /books/:id | 同新增，请提供完整字段，系统保留已借数量 |
| 管理 | DELETE /books/:id | 未全部归还时拒绝，归还后可物理删除 |
| 管理 | GET /admin/books?status=0 | 查询下架图书，省略 status 可查全部 |
| 管理 | PATCH /admin/books/:id/status | `{"status":0}` 下架，`{"status":1}` 上架 |
| 借阅 | POST /api/users/me/borrows | `{"book_id":1}`，用图书实际 ID |
| 借阅 | GET /api/users/me/borrows/current | 查看自己的未归还记录 |
| 借阅 | POST /api/users/me/borrows/return | `{"record_id":1}`，用借书响应中的 data.id |
| 借阅 | GET /api/users/me/borrows/history | 查看已归还记录 |

列表还支持 `keyword`、`id`、`isbn`、`min_count`、`max_count` 和 `sort`。排序值有 `newest`、`oldest`、`stock_asc`、`stock_desc`。库存范围筛选的是总册数，available 表示是否还有可借册数。

## 验证一次完整借还

1. 使用管理员权限新增一本库存为 1 的书，记下图书 ID。注册并登录普通读者。
2. 借这本书，保存借阅记录 ID。再次查询图书，可借数量为 0。另一个读者借同一本应收到 409。
3. 管理员下架后，读者按图书 ID 查询会收到 404。已借出的图书仍可归还，归还后库存为 1，重复归还应收到 404。
4. 重新上架，图书恢复可见。借期为 30 天。借还操作在事务内同步借阅记录和库存。编辑图书时，系统先查询图书，再计算并保存可借数量。请避免在读者借还同一本书时修改该书库存，以免覆盖刚更新的可借数量。

## 测试文件

- 执行 `go test ./...` 和 `go vet ./...` 可运行常规检查，无须配置 MySQL。
- 图书测试使用 `testdata/books.postman_collection.json`，先导入 50 条图书样本，再设置集合中的 baseUrl 和 adminToken。样本可借数量用于模拟库存，脚本不会创建对应的历史借阅。联调借还时建议新建图书。
- 用户与借阅场景使用独立的 `library_test` 库、18591 端口和两本测试书。操作步骤见 [联调说明](testdata/apifox/README.md)。测试入口已改用正式图书模型，不需要 overlay。
