package main

import "time"
import "fmt"



type customer struct{
	name string
	phone string
}
type order struct{
	id string
	amount float32
	status string
	createdAt time.Time //nanosecond precision
	customer //struct embedding
}


// o must be the pointer, agar mhi use kiya toh copy create hoti h
func (o *order)changeStatus(status string){
    o.status=status // struct automatically dereference krdeta h
}

func (o order)getAmount()float32{
	return o.amount; // sirf value get krrana h toh ,pointer use nhi krenge toh bhi chalega
}


//constructor hack :- return pointer thats why *order is the return type
func newOrder( id string, amount float32, status string) *order{
	myOrder:= order{
		id:id,
		amount:amount,
		status:status,
	}

	return &myOrder

}

func main(){


   newCustomer:=customer{
	name:"Akshay",
	phone:"5393848",
   }
	newOrder:=order{
		id:"1",
		amount:30,
		status:"rceived",
		customer:newCustomer,  //or customer: customer{name:"helo",phone:"24r24"}
		

	}
   
	// order1:=order{
	// 	id:"1",
	// 	amount:23.02,
	// 	// status:"pensing",
	// 	createdAt:time.Now(),
	// }


	// language:=struct{
	// 	name string
	// 	isGood bool

	// }{"golang",true}

	// myOrder1:=newOrder("1",30.50,"pending")


    // order1.changeStatus("Completed")
	fmt.Println("Order struct",newOrder)


	// fmt.Println("new lang",language);


	//agar object me koi value pass ni ki like status, toh khali space aega print me
	// bool -> false
}