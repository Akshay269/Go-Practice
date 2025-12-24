package main

import "fmt"

type paymenter interface {
	pay(amount float32)
	refund(amount float32, accountNum int)
}

type payment struct {
	gateway paymenter //gateway ka type paymenter wla h
}

func (p payment) makePayment(amount float32) {
	//    razorpaymentInstance:=razorpay{}
	//    razorpaymentInstance.pay(amount)
	p.gateway.pay(amount)
}
func (p payment) refundMoney(amount float32,accNum int){
	p.gateway.refund(amount,accNum)
}

type razorpay struct{} //razorpay struct
func (r razorpay) pay(amount float32) { //razorpay method
	fmt.Println("makeing payment throguth rzorpay", amount)
}

type fakepayment struct{}

func (f fakepayment) pay(amount float32) {
	fmt.Println("making payment using fakepaymentGW", amount)
}

type paypal struct{}

func (p paypal) pay(amount float32) {
	fmt.Println("payment throguh paypal", amount)
}
func (p paypal) refund(amount float32, accountNum int) {
	fmt.Println("refund of amount and accountnum", amount, accountNum)
}

func main() {

	// razorpayGW:=razorpay{} //instane lena h
	// fakepaymentGw:=fakepayment{}
	paypalPayementGW := paypal{}
	newpayment := payment{
		// gateway: razorpayGW,
		gateway: paypalPayementGW,
	}

	newpayment.makePayment(100)
	newpayment.refundMoney(100,3)
}
