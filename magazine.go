package mygotools

// Go类型名称与变量和函数名称遵循相同的规则：如果变量、函数或者类型以大写字母开头，它就会被认为是导出的，并且可以从外部包来访问
type Subscriber struct {
	Name   string
	Rate   float64
	Active bool
	// HomeAddress Address
	// 可以使用匿名字段来让内部struct访问更加简单
	Address
}

type Employee struct {
	Name   string
	Salary float64
	// HomeAddress Address
	// 可以使用匿名字段来让内部struct访问更加简单
	Address
}

type Address struct {
	Street     string
	City       string
	State      string
	PostalCode string
}
