package core

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadUserInput(prompt string) (string, error) {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func ShouldExit(input string) bool {
	s := strings.ToLower(strings.TrimSpace(input))
	return s == "" || s == "q" || s == "exit"
}
