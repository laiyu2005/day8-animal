package main

import (
	"day8/animal/animal" // 导入路径改为模块路径+包名
	"fmt"
)

func main() {
	fmt.Println("=== 会叫的动物 ===")

	zoo := []animal.Speaker{
		animal.Dog{Name: "旺财"},
		animal.Cat{Name: "咪咪"},
		animal.Cow{Name: "奶牛"},
	}

	for _, v := range zoo {
		fmt.Println(v.Speak()) // 多态调用
	}

	// 空接口万能容器
	box := []interface{}{42, 3.14, "hello", animal.Dog{Name: "小白"}}
	fmt.Println("\n空接口容器内容:")
	for _, x := range box {
		switch v := x.(type) {
		case int:
			fmt.Printf("int: %d\n", v)
		case float64:
			fmt.Printf("float64: %.2f\n", v)
		case string:
			fmt.Printf("string: %s\n", v)
		case animal.Dog:
			fmt.Printf("Dog: %s\n", v.Speak())
		default:
			fmt.Printf("未知类型: %T\n", v)
		}
	}

	// 交互式体验工厂
	fmt.Println("\n使用工厂创建动物, 请输入类型和名称(例: dog 小黑):")
	var kind, name string
	fmt.Scan(&kind, &name)
	speaker := animal.AnimalFactory(kind, name)
	if speaker != nil {
		fmt.Println(speaker.Speak())
	} else {
		fmt.Println("不支持的动物")
	}
}
