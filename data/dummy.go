package data

type User struct {
	ID   string
	Name string
	Age  int
}

var Users = []User{
	{ID: "1", Name: "Andi", Age: 21},
	{ID: "2", Name: "Albert", Age: 25},
}
