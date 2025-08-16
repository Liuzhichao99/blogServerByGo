package basecode

import "fmt"

//同一个包内函数同名会报错


func t1 () {
	fmt.Println("hello")

	s1 := fmt.Sprintf("world") //:= 是声明加赋值，不能重复声明同一个变量

	s2 := "666"

	fmt.Println(s1 + s2)

}