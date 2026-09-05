package main

import (
	"flag"
	_ "routers"

	"biliver.com/easygo"
)

var (
	c bool
	k string
)

func init() {
	flag.BoolVar(&c, "c", false, "create")
	flag.StringVar(&k, "k", "", "key")
}

func main() {

	flag.Parse()
	if c == true {
		easygo.CreateLicense(k)
		return
	}

	//easygo.LoadLicense()

	easygo.Run()
}
