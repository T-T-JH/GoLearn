# Go 学习笔记

#### 包含哪些内容

**Go 的一些语法**

- 编写测试
- 用参数和返回类型声明函数
- `if`，`const`，`switch`
- 声明变量和常量

**TDD 过程以及步骤的重要性**

- *编写一个失败的测试，并查看失败信息*，我们知道现在有一个为需求编写的 *相关* 的测试，并且看到它产生了 *易于理解的失败描述*
- 编写最少量的代码使其通过，以获得可以运行的程序
- *然后* 重构，基于我们测试的安全性，以确保我们拥有易于使用的精心编写的代码

### 创建模块并进行测试

初始化模块

```go
go mod init modoule_name
```

编写`Hello.go`定义Hello()函数

```go
package main

import "fmt"		

func Hello(name string , language string) string {
	if name == "" {
		name = "World"
	}
	if language == "Spanish" {
		return "Hola, " + name
	}
	return "Hello, " + name
}

func main()	{
	fmt.Println(Hello("" ,""))
}
```

编写`Hello_test.go`测试 (测试代码命名必须以_test结尾)

```go
package main

import "testing"			//testing是测试专用的包

func TestHello (t *testing.T){
    //定义一个复用函数 t *testing.T 是测试规范写法
    assertCorrectMessage := func (t *testing.T , got string , want  string){ 
        
        t.Helper()			//使用 Helper（错误信息清晰）
        if got != want {
            t.Errorf ("got %q want %q" , got , want)
        }
    }

    t.Run("says hello to people", func(t *testing.T){
        got := Hello("Alice" , "")
        want := "Hello, Alice"
        assertCorrectMessage (t , got , want)
    })

    t.Run("It's an empty string" , func(t *testing.T){
        got := Hello("" , "")
        want := "Hello, World"
        assertCorrectMessage (t , got , want)
    })
}
```

写完测试文件后,再当前文件目录下使用`go test`命令进行测试

```
--- FAIL: TestHello (0.00s)				//失败案例返回
    --- FAIL: TestHello/It's_an_empty_string (0.00s)
        hello_test.go:22: got "Hello, " want "Hello, World"
FAIL
exit status 1
FAIL    test1   0.727s
```

### 基准测试

```go
func BenchmarkRepeat(b *testing.B) {		//使用*testing.B
    for i := 0; i < b.N; i++ {
        Repeat("a")
    }
}
```

用 `go test -bench=.` 来运行基准测试。 (如果在 `Windows Powershell `环境下使用 `go test -bench="."`)

`testing.B` 可使你访问隐性命名（cryptically named）`b.N`。

基准测试运行时，代码会运行 `b.N` 次，并测量需要多长时间。

代码运行的次数不会对你产生影响，测试框架会选择一个它所认为的最佳值，以便让你获得更合理的结果。

### Rune

`rune` 是 Go 语言中用于表示**Unicode 码点（code point）**的类型，本质上是 `int32` 的别名。

#### 核心概念对比

表格

复制

| 概念   | 说明                                    | 示例           |
| :----- | :-------------------------------------- | :------------- |
| `byte` | uint8 的别名，表示**单个字节**（ASCII） | `'a'` = 97     |
| `rune` | int32 的别名，表示**Unicode 字符**      | `'你'` = 20320 |

#### 为什么需要 rune？

Go 字符串使用 **UTF-8 编码**，一个字符可能占 1~4 个字节：

```go
s := "你好Go"

// 用 byte 遍历（错误示范！）
for i := 0; i < len(s); i++ {
    fmt.Printf("%c ", s[i])  // 输出乱码：ä ½ å ¥ G o
}

// 用 rune 遍历（正确方式）
for i, r := range s {
    fmt.Printf("索引%d: %c (码点:%d)\n", i, r, r)
}
// 输出：
// 索引0: 你 (码点:20320)
// 索引3: 好 (码点:22909)  
// 索引6: G (码点:71)
// 索引7: o (码点:111)
```

### `Range`语法

在`go`中,经常会通过range语法来遍历集合类型中的数据

```go
// 只要值，忽略索引（使用空白标识符 _）
for _, v := range slice { ... }
nums []int{1 , 2 , 3}
// 切片 - 只返回值
    for _,number := range numbers{
        fmt.Println("num : %d" , number)
    } 

 // 2. 映射 - 返回键和值
    m := map[string]int{"a": 1, "b": 2}
    for k, v := range m {
        fmt.Printf("键:%s 值:%d\n", k, v)  // 顺序不固定
    }
// 只要索引（常用于只需要位置的情况）
for i := range slice { ... }

// 通道只有一个返回值
ch := make(chan int, 2)
//通道 - 只返回值
ch <- 1; ch <- 2; close(ch)
for v := range ch {
        fmt.Println(v)  // 输出: 1, 2
}

```

| 特性         | `fmt.Println`           | `fmt.Printf`         |
| :----------- | :---------------------- | :------------------- |
| **用途**     | 通用输出，自动格式化    | 格式化字符串输出     |
| **格式控制** | ❌ 无                    | ✅ 有（格式化动词）   |
| **换行**     | 自动添加 `\n`           | 需手动添加 `\n`      |
| **参数类型** | 任意类型，`%v` 默认格式 | 需匹配格式化动词     |
| **典型场景** | 调试打印、简单输出      | 需要精确控制输出格式 |

```go
// 带换行
fmt.Println(args...)     // 空格分隔 + 换行
fmt.Printf(format, ...)  // 格式化（需手动\n）

// 不带换行
fmt.Print(args...)       // 无分隔无换行

// 返回字符串（不输出到控制台）
s := fmt.Sprintf(format, ...)   // 格式化字符串
s := fmt.Sprint(args...)        // 默认格式字符串
```

### 常用格式化动词

| 动词  | 说明           | 示例                                 |
| :---- | :------------- | :----------------------------------- |
| `%v`  | 默认格式       | `fmt.Printf("%v", 123)` → `123`      |
| `%+v` | 结构体带字段名 | 输出 `{Name:Alice Age:25}`           |
| `%#v` | Go 语法表示    | `fmt.Printf("%#v", "hi")` → `"hi"`   |
| `%T`  | 类型           | `fmt.Printf("%T", 3.14)` → `float64` |
| `%t`  | 布尔值         | `%t`, `true`/`false`                 |
| `%d`  | 十进制整数     | `%d`, `123`                          |
| `%x`  | 十六进制       | `%x`, `7b`                           |
| `%f`  | 浮点数         | `%.2f` → `3.14`                      |
| `%s`  | 字符串         | `%s`, `hello`                        |
| `%c`  | 字符（rune）   | `%c`, `'A'`                          |
| `%q`  | 带引号字符串   | `%q`, `"hello"`                      |
| `%p`  | 指针地址       | `%p`, `0xc0000140a0`                 |

### 切片

Go 语言中的**切片（slice）不是集合的某一项**，它本身是一个**动态数组/序列容器**，可以包含**多项（多个元素）**

|    语言    |  类似概念   |
| :--------: | :---------: |
|   Python   |   `list`    |
| JavaScript |   `Array`   |
|    Java    | `ArrayList` |
|    C++     |  `vector`   |

| 函数                  | 作用                     | 示例                                      |
| :-------------------- | :----------------------- | :---------------------------------------- |
| `len(s)`              | 获取长度（元素个数）     | `len([]int{1,2})` → `2`                   |
| `cap(s)`              | 获取容量（底层数组大小） | `cap(make([]int, 2, 5))` → `5`            |
| `make()`              | 创建一个切片             | `s := make([]int, 0, 10)// 长度0，容量10` |
| `append(s, elems...)` | 追加元素，返回新切片     | `append([]int{1}, 2, 3)`                  |
| `copy(dst, src)`      | 复制切片，返回复制个数   | `copy(dst, src)`                          |

#### 切片表达式（语法糖）

Go 通过**切片表达式**实现切割、重组，这不是方法，但是核心操作：

```go
s := []int{0, 1, 2, 3, 4, 5}

// 切割语法：s[low:high]（左闭右开）
s[1:4]   // [1 2 3]      索引 1到3
s[:3]    // [0 1 2]      从头开始到索引2
s[3:]    // [3 4 5]      从索引3到末尾
s[:]     // [0 1 2 3 4 5] 完整复制

// 扩展切片（带容量限制）
s[1:4:4] // [1 2 3]，且新切片容量=4-1=3
```

#### **标准库**`import "sort"`

| `sort.Ints(s)`        | 整数切片升序排序 |
| :-------------------- | :--------------- |
| `sort.Float64s(s)`    | 浮点切片排序     |
| `sort.Strings(s)`     | 字符串切片排序   |
| `sort.Slice(s, less)` | 自定义排序       |
| `sort.Search(n, f)`   | 二分查找         |

### 结构体

声明一个结构体

```go
type Rectangle struct {
    Width float64
    Height float64
}
```

如何使用,调用方法

```go
// 创建实例
rectangle := Rectangle{Width: 3, Height: 4}

//调用
rectangle.Width
```

### 方法

声明方法的语法跟函数差不多，因为他们本身就很相似。唯一的不同是方法接收者的语法 `func(receiverName ReceiverType) MethodName(args)`。

```go
type Rectangle struct {
    Width  float64
    Height float64
}

func (r Rectangle) Area() float64 {
    return 0
}

//函数对比
func Area(width float64, height float64) float64 {
    return width * height
}

type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return 0
}
```

### 接口

定义

需要**多态**（用统一方式处理不同类型）时才定义接口

```go
type Shape interface {
    Area() float64		//定义一个Area()方法,返回float类型
}
```

- **接口是隐式实现**：Go 中没有 `implements` 关键字，只要类型实现了接口的所有方法，它就自动实现了该接口

