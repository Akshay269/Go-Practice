package main

import "fmt"
//by value copy hogyi h, copy h original num ki
// func changeNum(num int) {
// 	num = 5
// 	fmt.Println("In change num",num)
// }


//by refe
func changeNumRef(num *int){
	*num=5 //derefernce
	fmt.Println("In change num",*num)

}

func main() {

	num:=1
	changeNumRef(&num)

	fmt.Println("changed num in main",num) // original hi print hoga

	//if I want to change the value of num in another function, copy bhejne k jagh ham us number by refernece pass krnege

}