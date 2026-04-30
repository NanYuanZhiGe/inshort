package msgq

import "fmt"

func Hello(name string) (string, error) {
	return fmt.Sprintf("Hi! %s", name), nil
}
