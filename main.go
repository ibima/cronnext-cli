package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	count := flag.Int("count", 5, "number of upcoming runs to print")
	from := flag.String("from", "", "start time in RFC3339 (default is now)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: cronnext [flags] <expression>")
		fmt.Fprintln(os.Stderr, "example: cronnext 0,15,30,45 --count 5")
		flag.PrintDefaults()
	}
	flag.Parse()
	_ = count
	_ = from
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	fmt.Fprintln(os.Stderr, "cron planner is not wired up yet")
	os.Exit(1)
}
