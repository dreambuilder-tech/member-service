# 用户服务
**用户相关业务以及其他杂项**

## 开发规范

***Less is More.***

### 环境相关
**1、设置统一的`Git`换行符标准**

`git config --global core.autocrlf input`

`git config --global core.eol lf`

**2、三方框架**
配置中心和服务注册发现用`etcd`

同步消息模型用`rpcx`

异步消息模型用`nats-core`

将来需要ACK或消息持久化时再考虑使用`nats-jetstream`或`rabbitMQ`

日志尽量使用封装了一层的`zapx`传入`context`方便记录`traceID`，也可直接使用`zap`

定时作业用`cron`，暂时不用考虑平行扩展后并发执行作业的问题

`Http`请求用`resty`，用法参考`common-lib/utils/sms`

**3、代码提交**

新增分支尽量使用`rebase`命令压缩`commits`后再将代码合并到主要分支，保持主要分支`commit`记录足够清晰

### RPC调用
1、调用层级：`internal/rpc/handler` -> `internal/service` -> `internal/model`

2、当前服务需注册的`RPC`接口放在`internal/rpc/handler`目录下，且在`common-lib/rpcx`下编写入口函数供其他服务调用

3、当前服务必须通过`common-lib/rpcx`调用其他服务的`RPC`接口

4、与客户端接口相关的`RPC`调用，需要区分`系统错误`和`业务错误`的场景下，参考`member_service.Login`的响应构造

5、响应`code`在`consts/codex`下定义，不要模糊系统和业务级`code`

### 数据访问
**1、所有`db`操作必须写在`internal/model`目录，不可在`handler`或`service`层里直接使用`gorm`函数，除了事务可以在`service`层里写**

**2、`internal/model`目录下以`实际表名`作为go文件名**

**3、不需要`repository`层，不需要以注入的方式赋值`db`或`redis`**

**4、建议数据库操作方式：以`service`层调用为例，用表`struct`作为`receiver`进行相关操作**
```
member := new(model.Member)
if err := member.GetByAccount(ctx, db.Member, req.Account); err != nil {
    return nil, err
}

type Member struct {
    ID          int64  `gorm:"column:id"`
    Account     string `gorm:"column:account"`
    Phone       string `gorm:"column:phone"`
    NickName    string `gorm:"column:nickname"`
    Avatar      string `gorm:"column:avatar"`
    Email       string `gorm:"column:email"`
    Password    string `gorm:"column:password"`
    PIN         int    `gorm:"column:pin"`
    Lang        string `gorm:"column:lang"`
    Status      int    `gorm:"column:status"`
    LastLoginAt int64  `gorm:"column:last_login_at"`
    LastLoginIP string `gorm:"column:last_login_ip"`
    LoginTimes  int    `gorm:"column:login_times"`
    RegisterIP  string `gorm:"column:register_ip"`
    CreatedAt   int64  `gorm:"column:created_at"`
}

func (*Member) TableName() string {
	return "member"
}

func (m *Member) GetByAccount(ctx context.Context, db *gorm.DB, account string) error {
	return db.WithContext(ctx).Where("`account` = ?", account).Take(m).Error
}
```

**5、必须传入`db`层`context`和`db`实例**

**6、不涉及到排序的情况下查询一条记录，请使用`Take()`而不是`First()`**

**7、尽量避免依赖`gorm`框架的魔法行为，比如不要使用`db.Model(&member{})`，使用`db.Table(m.TableName())`，
不要使用`Save()`，保证生成的`SQL`语句可控**

**8、service层使用事务示例：**
```
if errX := dbs.Admin.Transaction(func(tx *gorm.DB) error {
    err = userPerm.CreateOrUpdate(c.Request.Context(), tx, uid, permsJSON)
    if err != nil {
        zap.L().Error("failed to update permissions", zap.Error(err))
        app.InternalError(c, "failed to update permissions")
        return err
    }
}); errX != nil {
    app.InternalError(c, "failed to execute transaction")
    return
}
```
**这样调用就不需要手写`Rollback`和`Commit`了，函数返回错误自动回滚，返回`nil`自动提交**

**8、`Redis`的相关操作可以参考`/internal/caches/member.go`，避免缓存`Keys`维护混乱和业务里很多`Json`序列化代码**
```
func (m *MemberCache) key(memberID int64) string {
    // Key命名统一格式：project:model:arguments
    return fmt.Sprintf("wallet:member:%d", memberID)
}
```
**9、多个服务使用的`Key`在`common-lib/consts/rds_keys/`里维护，可编写函数**
```
func MemberInfo(memberID int64) string {
    return fmt.Sprintf("wallet:member:info:%d", memberID)
}
```

### 其他规范
1、`网关层`下发请求时，`用户ID`及其他信息必须`显式入参`RPC调用，不可使用`context`隐式传递

2、不要在`handler`层写业务逻辑，最多只写参数的校验和`Redis锁`之类的逻辑，不能在`handler`层里使用`DB`实例

3、不推荐声明空`struct`作为`service`的`receiver`，按不同目录不同包名来隔离函数进行调用即可
```
// 不建议使用方式
svr := new(service.MemberService)
svr.Login()

// 建议使用方式，非硬性规定
member_service.Login()
```

3、不可在循环里访问`db`或`redis`，使用批量查询/更新或`redis`的管道

4、不要牵强的使用`chan`，只在最适合的场景或业务下使用

5、尽量保证`context.Context`往下传递，且`context`和`db`类参数放在最前

6、结构体要以指针的方式`*struct` or `[]*struct`在函数间传递，避免隐式`deep-copy`

### 代码维护
1、不再使用或功能迭代后的旧代码不要注释，直接删掉

2、写工具类函数前做全局搜索，避免代码冗余，重复造轮子

3、`SQL`脚本放入`/resource/sql`目录，`CREATE`和`ALTER`语句根据表名文件归类

4、业务自定义`type`建议放入`common-lib/consts/`目录

5、不能在`common-lib`里写表结构，否则会陷入强耦合的发版地狱

### SQL
1、每张表必须建`BIGINT`的`id`主键自增列，如有用到`雪花ID`做唯一索引即可

2、时间字段可以用`BIGINT`或`timestamp`，但和前端对接的字段必须是`UNIX`时间戳

3、数据库所有列都不允许`NULL`，根据需要给`DEFAULT`值即可，除非特殊情况如允许为空又需要确保唯一的情况

4、前端用户`ID`尽量命名为`member_id`

#### 脚本示例
```
DROP TABLE IF EXISTS `admin`.`user`;

CREATE TABLE `admin`.`user` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(40) NOT NULL DEFAULT '' COMMENT '用户名',
    `password` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '密码',
    `google_auth` VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'Google动态密码',
    `google_auth_img` VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'Google动态二维码',
    `status` INT NOT NULL DEFAULT 0 COMMENT '状态, 0=未启用, 1=启用',
    `role_id` INT NOT NULL DEFAULT 0 COMMENT '角色ID',
    `modify_pwd_date` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '上次修改密码时间',
    `is_super` INT NOT NULL DEFAULT 0 COMMENT '超级管理员, 0=否, 1=是',
    `created_at` BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE `idx_name` (`name`) USING BTREE
) ENGINE=INNODB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COMMENT='管理员账号';
```

### 代码风格
1、函数声明尽量简洁准确，在保证高可读的前提下尽量简短

2、函数内的变量声明可以尽量简短不考虑可读，前提是保证函数的逻辑清晰

3、如实在需要在代码里写复杂的`RAW SQL`语句，`T-SQL`关键词全部大写，如`SELECT`、`WHERE`、`IN`等


















