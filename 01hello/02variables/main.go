package main

import "fmt"

const LoginToken string="ghabbhhjd" //Public

//var jwtToken int =30000
func main() {
	var username string = "srikara"
	fmt.Println(username)
	fmt.Printf("Variable is of type: %T \n", username)

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type: %T \n", isLoggedIn)

	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type: %T \n", smallVal)

	var smallFloat float32 = 255.445555555133443
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type: %T \n", smallFloat)

	//default values and some aliases

	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Println("Variables is of type:%T \n", anotherVariable)

	//implict type
	var website = "learncodeonline.in"
	fmt.Println(website)
	
	//no var style
	numberofUser := 300000.00
	fmt.Println(numberofUser)

	fmt.Println(LoginToken)
	fmt.Println("Variables is of type:%T \n", LoginToken)

}
