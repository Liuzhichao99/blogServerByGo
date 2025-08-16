package qs

import "fmt"

type Operated struct {
    // Row int //一维用不上这个
    Column int
}

func Bag01() {
	 
    var (
        max int
        row int
        )
        
    fmt.Scan(&row,&max)

	vv := make([][2]int,row) //体积和价值
    // vv := [row][2]int //体积和价值.这是错误写法，不能用变量,只能常量。要用变量就要用make
    // ma := make([row]int)//01矩阵，由于一个物品只有一个，就只是1维
    // re := []Operated{} //记录要还原的

	current := max //剩余背包体积
	currentValue := 0//当前价值
	mValue := 0//最大价值
    
    for i := 0; i < row; i++ {
        fmt.Scan(&vv[i][0],&vv[i][1])//记录体积和价值
    }
    
    for i := 0; i < row; i++ {
        for j := i; j < row; j++ {
			if (current < vv[j][0] ) {
				continue
			}
			// obj := Operated{i}
            // append(re,obj)

			currentValue += vv[j][1]
			current -= vv[j][0]
        }

		if(mValue<currentValue) {
			mValue = currentValue
		}
		current = max
		currentValue = 0
    }

	fmt.Print(mValue)
}