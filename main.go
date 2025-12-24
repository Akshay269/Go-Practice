package main

import "fmt"

func main() {
	// var conferenceName = "Go Conference"
	// conferenceName1 := "Node js conference" // only used inside a function, variable declaration and value assignment ek line me hi krna h
	// fmt.Printf("This is %T\n", conferenceName1)
	// const conferenceTickets = 50
	// var remainingTickets = 50
	// fmt.Println("Welcome to", conferenceName, "booking application")
	// fmt.Println("Get your tickets here to attend")

	// fmt.Println("We have total of ", conferenceTickets, "available and", remainingTickets, "are left")

	// var username string
	// var userTickets int

	// fmt.Scan(&username)
	// fmt.Printf("User %v bookd %v tickets", username, userTickets)

	// var a, b, c int = 1, 2, 4

	// fmt.Println(a)
	// fmt.Println(b)

	// fmt.Println(c)

	// var d,e = 5,"Hello"
	// fmt.Println(d)
	// fmt.Println(e)

	// f,g:=4,"Word"

	// var (
	// 	a int
	// 	b string
	// 	c int = 5
	// )

	// fmt.Printf("%#v",d);

	//%t -> bool




	// var arr1=[3]int{1,3,4}
	// arr2:=[5]int{2,4,5,5,6}
	// fmt.Println(arr1)
	// fmt.Println(arr2)


	// var arr3=[4]int{1:4,3:10}
	// fmt.Println(arr3)





	//slice
    // var arr4=[5]int{3,54,7,5,3}
	// myslice:=arr4[2:4]

	// fmt.Printf("mySLice= %v\n",myslice);



	// myslice2:=make([]int,5,6)
	
	// myslice2=append(myslice2,4,5)
	// fmt.Println(myslice2);


	// fruits := [3]string{"apple", "orange", "banana"}

	// for idx,val := range fruits{
	// 	fmt.Printf("%v\t%v\n",idx,val)
	// }

	// fmt.Print(myfunc(1,40))

	// myfunc(1)

	//  var w=map[int]string{1:"Akshay"}
	

	// for k,v :=range w{
    //    fmt.Printf("%v : %v",k,v)
	// }

	array:=[]int{1,2,3}
	fmt.Println("Sum of 1 and 2 and 3",sum(array...))



}


// func myfunc(x int) int{
// 	if x==4{
// 		return 0
// 	}
// 	fmt.Println(x);
// 	return myfunc(x+1)
// }

// func fact(x float64) (y float64){
// 	if x>0 {
// 		y=x*fact(x-1)
// 	} else {
// 		y=1
// 	}
// 	return
// }

func sum(nums ...int)int{
	total:=0
	for _,n:=range nums{
		total+=n
	}
	return total
}


