package main

import (
	"fmt"
	"math"
	"os"
)

func main() {
	var CostPerDay float64
	var duration int
	var username string
	var LinklyCommission float64
	var length int
	var Breadth int
	fmt.Println("Hello, Please enter your good name...")
	fmt.Scan(&username)
	fmt.Printf("Hey %v, Welcome to LinklyMedia\n", username)
	fmt.Println("Enter the size Billbord in Sq feet ...\nlength: ")
	fmt.Scan(&length)
	println("Breadth: ")
	fmt.Scan(&Breadth)
	size := length * Breadth
	fmt.Println("Enter the Cost per Day: ")
	fmt.Scan(&CostPerDay)
	fmt.Printf("COST PER DAY is %v\n", CostPerDay)
	if CostPerDay <= 0 {
		println("Cost per Day cannot be less than 0 !!")
		os.Exit(1)
	}
	println("Enter the duration for the billboard")
	fmt.Scan(&duration)
	if duration < 7 {
		println("Duration Cannot be less than a week")
		os.Exit(1)
	}
	raw_cost := CostPerDay * float64(duration)
	fmt.Printf("Raw Cost: %v\n", raw_cost)
	fmt.Printf("Size of your BillBoard: %v\n", size)
	fmt.Printf("Printing and Mounting Charges: %v\n", size*15)
	if CostPerDay <= 1000 {
		LinklyCommission = 1.07
	} else if CostPerDay > 1000 {
		LinklyCommission = 1.06
	} else if CostPerDay > 10000 {
		LinklyCommission = 1.05
	} else {
		LinklyCommission = 1.07
	}
	fmt.Printf("LinklyMedia Comission is %v\n", math.Round(raw_cost*LinklyCommission-raw_cost))
	gst := raw_cost * LinklyCommission * 1.18
	OtherCharges := gst * 1.02
	fmt.Printf("GST(18%%): %v\n", math.Round(gst-raw_cost*LinklyCommission))
	fmt.Printf("Other Charges: %v\n", math.Round(OtherCharges-gst))
	TotalCost := math.Round(OtherCharges)
	fmt.Printf("Total Amount: %v\n", math.Round(TotalCost))
	cost1 := math.Ceil(TotalCost / 2)
	cost2 := math.Floor(TotalCost / 2)
	fmt.Printf("Dear %v, LinklyMedia has a policy where you have to pay the half of the cost now\nAnd other half after your Billoard is live.\nInitial payment: %v\nFinal payment: %v", username, cost1, cost2)

}
