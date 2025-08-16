package main

// import "fmt"
// import "server/test/basecode"
//导入自己项目下包下的go方法需要导入对应的包路径。
/*
其中go.mod文件夹下，存放了项目的module名字。module server。包目录开头要用module再加对应的路径。

//同一个包内函数同名会报错

//如果末尾路径相同可能会出现冲突，编译报错。
"yourproject/basecode"         // 默认包名是 basecode
"yourproject/server/basecode"  // 默认包名也是 basecode
basecode.Train() // ❌ 编译报错：包名冲突
解决方法就是取别名
bc "yourproject/basecode"
srvbc "yourproject/server/basecode"

调用时。  
bc.Train()
srvbc.Train()


*/

import "fmt"
import "server/test/basecode"

func main() {
	vv := [row][2]int
	vv [0][0] =1
	fmt.Println("开始执行对应的函数，结果如下：")
	basecode.T1();
}
