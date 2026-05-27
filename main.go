package main

import (
	"flag"
	"fmt"
	"os"
	"time"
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
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *count < 1 {
		fmt.Fprintln(os.Stderr, "count must be at least 1")
		os.Exit(2)
	}

	start := time.Now()
	if *from != "" {
		parsed, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid --from: %v\n", err)
			os.Exit(2)
		}
		start = parsed
	}

	schedule, err := Parse(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid expression: %v\n", err)
		os.Exit(2)
	}

	next := schedule.Next(start)
	for i := 0; i < *count; i++ {
		if next.IsZero() {
			fmt.Fprintln(os.Stderr, "no upcoming run found within five years")
			os.Exit(1)
		}
		fmt.Println(next.Format("2006-01-02 15:04 MST"))
		next = schedule.Next(next)
	}
}
