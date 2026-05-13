package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("Name is required")
	}

	message := fmt.Sprintf(randmoFormats(), name)
	return message, nil
}

func MultiGreetings(names []string) (map[string]string, error) {
	if len(names) == 0 {
		return nil, errors.New("Names is reuired")
	}

	grretingMessages := make(map[string]string)

	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		grretingMessages[name] = message
	}

	return grretingMessages, nil
}

func randmoFormats() string {
	formats := []string{
		"Hi, %v. welcom!",
		"Great to see you, %v!",
		"Hail, %v! Well met!",
	}

	return formats[rand.Intn(len(formats))]

}
