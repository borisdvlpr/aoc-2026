package main

import (
	"fmt"
	"strings"
)

func partTwo() {
	fmt.Println(findPeriod(strings.Join(readCodes(), "")))
}
