package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func confirm(question string) (bool, error) {
	fmt.Printf("%s? [Y/n]: ", question)
	answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && answer != "") {
		return false, err
	}
	fmt.Println()
	answer = strings.TrimSpace(answer)
	return answer == "" || answer == "y" || answer == "Y", nil
}
