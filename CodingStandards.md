# 编码规范

## 工程化要求

提交代码时，必须使用 gofmt 工具格式化代码。

提交代码前，必须使用 go vet 工具静态分析代码实现。

```Bash
$ go vet notebook/init.go
# command-line-arguments
notebook/init.go:141:14: k8s.io/klog/v2.Errorf call has arguments but no formatting directives
notebook/init.go:706:14: k8s.io/klog/v2.Errorf call has arguments but no formatting directives
notebook/init.go:713:14: k8s.io/klog/v2.Errorf call has arguments but no formatting directives
notebook/init.go:2415:14: k8s.io/klog/v2.Errorf call has arguments but no formatting directives
notebook/init.go:2514:14: k8s.io/klog/v2.Errorf call has arguments but no formatting directives
```

## 编码规范

### 大小约定

- 单个文件长度尽量不超过 1000 行。
- 单个函数长度尽量不超过 100 行。
- 单个函数圈复杂度尽量不超过 10，禁止超过 15。
- 单个函数中嵌套不超过 3 层。
- 单行注释尽量不超过 120 个字符。
- 单行语句尽量不超过 120 个字符。
- 当单行代码超过 80 个字符时，就要考虑分行。分行的规则是以参数为单位将从较长的参数开始换行，以此类推直到每行长度合适。

```Bash
So(z.ExtractTo(
    path.Join(os.TempDir(), "testdata/test2"),
    "dir/", "dir/bar", "readonly"), ShouldBeNil)
```

- 当单行声明语句超过 80 个字符时，就要考虑分行。分行的规则是将参数按类型分组，紧接着的声明语句的是一个空行，以便和函数体区别：

```Go
// NewNode initializes and returns a new Node representation.
func NewNode(
    importPath, downloadUrl string,
    tp RevisionType, val string,
    isGetDeps bool) *Node {
    n := &Node{
        Pkg: Pkg{
            ImportPath: importPath,
            RootPath:   GetRootPath(importPath),
            Type:       tp,
            Value:      val,
        },
        DownloadURL: downloadUrl,
        IsGetDeps:   isGetDeps,
    }
    n.InstallPath = path.Join(setting.InstallRepoPath, n.RootPath) + n.ValSuffix()
    return n
}
```

### 导入规范

- 使用 goimports 工具，在保存文件时自动检查 import 规范。
- 如果使用的包没有导入，则自动导入；如果导入的包没有被使用，则自动删除。
- 强制使用分行导入，即便仅导入一个包。
- 导入多个包时注意按照类别顺序并使用空行区分：标准库包、程序内部包、第三方包。
- 禁止使用相对路径导入。
- 禁止使用 Import Dot（“.”） 简化导入。
- 在所有其他情况下，除非导入之间有直接冲突，否则应避免导入别名。

### 缩进、括号和空格约定

- 缩进、括号和空格都使用 gofmt 工具处理。
- 强制使用 tab 缩进。
- 强制左大括号不换行。
- 强制所有的运算符和操作数之间要留空格。

### 命名规范

- 所有命名遵循 “意图” 原则。

### 包、目录命名规范

- 包名和目录名保持一致。一个目录尽量维护一个包下的所有文件。
- 包名为全小写单词， 不使用复数，不使用下划线。
- 包名应该尽可能简短。

### 文件命名规范

文件名为全小写单词，使用 “_” 分词。Golang 通常具有以下几种代码文件类型：

- 业务代码文件
- 模型代码文件
- 测试代码文件
- 工具代码文件

### 标识符命名规范

- 短名优先，作用域越大命名越⻓且越有意义。

### 变量、常量名

- 变量命名遵循驼峰法。
- 常量使用全大写单词，使用 “_” 分词。
- 首字母根据访问控制原则使用大写或者小写。
- 对于常规缩略语，一旦选择了大写或小写的风格，就应当在整份代码中保持这种风格，不要首字母大写和缩写两种风格混用。以 URL 为例，如果选择了缩写 URL 这种风格，则应在整份代码中保持。错误：UrlArray，正确：urlArray 或 URLArray。再以 ID 为例，如果选择了缩写 ID 这种风格，错误：appleId，正确：appleID。
- 对于只在本文件中有效的顶级变量、常量，应该使用 “_” 前缀，避免在同一个包中的其他文件中意外使用错误的值。

```Bash
var (
  _defaultPort = 3000
  _defaultUser = "user"
)
```

- 若变量、常量为 bool 类型，则名称应以 Has、Is、Can 或 Allow 开头：

```Go
var isExist bool
var hasConflict bool
var canManage bool
var allowGitHook bool
```

- 如果模块的功能较为复杂、常量名称容易混淆的情况下，为了更好地区分枚举类型，可以使用完整的前缀：

```Bash
type PullRequestStatus int
const (
    PULL_REQUEST_STATUS_CONFLICT PullRequestStatus = iota
    PULL_REQUEST_STATUS_CHECKING
    PULL_REQUEST_STATUS_MERGEABLE
)
```

### 函数、方法名

- 函数、方法（结构体或者接口下属的函数称为方法）命名规则： 动词 + 名词。
- 若函数、方法为判断类型（返回值主要为 bool 类型），则名称应以 Has、Is、Can 或 Allow 等判断性动词开头：

```Go
func HasPrefix(name string, prefixes []string) bool { ... }
func IsEntry(name string, entries []string) bool { ... }
func CanManage(name string) bool { ... }
func AllowGitHook() bool { ... }
```

### 结构体、接口名

- 结构体命名规则：名词或名词短语。
- 接口命名规则：以 ”er” 作为后缀，例如：Reader、Writer。接口实现的方法则去掉 “er”，例如：Read、Write。

```Go
type Reader interface {
    Read(p []byte) (n int, err error)
}

// 多个函数接口
type WriteFlusher interface {
 　　Write([]byte) (int, error)
   　Flush() error
}
```

### 空行、注释、文档规范

#### 空行

- 空行需要体现代码逻辑的关联，所以空行不能随意，非常严重地影响可读性。
- 保持函数内部实现的组织粒度是相近的，用空行分隔。

#### 注释与文档

Golang 的 go doc 工具可以根据注释生成代码文档，所以注释的质量决定了代码文档的质量。

##### 注释风格

- 统一使用中文注释，中西文之间严格使用空格分隔，严格使用中文标点符号。
- 注释应当是一个完整的句子，以句号结尾。
- 句子类型的注释首字母均需大写，短语类型的注释首字母需小写。
- 注释的单行长度不能超过 80 个字符。

##### 包注释

- 每个包都应该有一个包注释。包注释会首先出现在 go doc 网页上。包注释应该包含：
  - 包名，简介。
  - 创建者。
  - 创建时间。
- 对于 main 包，通常只有一行简短的注释用以说明包的用途，且以项目名称开头：

```Bash
// Gogs (Go Git Service) is a painless self-hosted Git Service.
package main
```

- 对于简单的非 main 包，也可用一行注释概括。
- 对于一个复杂项目的子包，一般情况下不需要包级别注释，除非是代表某个特定功能的模块。
- 对于相对功能复杂的非 main 包，一般都会增加一些使用示例或基本说明，且以 Package 开头：

```Python
  /*
  Package regexp implements a simple library for regular expressions.
  The syntax of the regular expressions accepted is:
      regexp:
          concatenation { '|' concatenation }
      concatenation:
          { closure }
      closure:
          term [ '*' | '+' | '?' ]
      term:
          '^'
          '$'
          '.'
          character
          '[' [ '^' ] character-ranges ']'
          '(' regexp ')'
  */
  package regexp
```

- 对于特别复杂的包说明，一般使用 doc.go 文件用于编写包的描述，并提供与整个包相关的信息。

#### 函数、方法注释

每个函数、方法（结构体或者接口下属的函数称为方法）都应该有注释说明，包括三个方面（顺序严格）：

- 函数、方法名，简要说明。
- 参数列表，每行一个参数。
- 返回值，每行一个返回值。

```Go
// NewtAttrModel，属性数据层操作类的工厂方法。
// 参数：
//                 ctx：上下文信息。
// 返回值：
//                 属性操作类指针。
func NewAttrModel(ctx *common.Context) *AttrModel {}
```

- 如果一句话不足以说明全部问题，则可换行继续进行更加细致的描述：

```Bash
// Copy copies file from source to target path.
// It returns false and error when error occurs in underlying function calls.
```

- 若函数或方法为判断类型（返回值主要为 bool 类型），则注释以 `<name> returns true if` 开头

```Go
// HasPrefix returns true if name has any string in given slice as prefix.
func HasPrefix(name string, prefixes []string) bool { ...
```

#### 结构体、接口注释

每个自定义的结构体、接口都应该有注释说明，放在实体定义的前一行，格式为：名称、说明。同时，结构体内的每个成员都要有说明，该说明放在成员变量的后面（注意对齐），例如：

```Go
// User，用户实例，定义了用户的基础信息。
type User struct{
    Username  string        // 用户名
    Email     string        // 邮箱
}
```

### 其它说明

- 当某个部分等待完成时，用 TODO(Your name): 开头的注释来提醒维护人员。
- 当某个部分存在已知问题进行需要修复或改进时，用 FIXME(Your name): 开头的注释来提醒维护人员。
- 当需要特别说明某个问题时，可用 NOTE(You name): 开头的注释。

其他参考：

https://github.com/xxjwxc/uber_go_guide_cn?tab=readme-ov-file

参考：

https://go.dev/wiki/CodeReviewComments

https://go.dev/doc/effective_go
