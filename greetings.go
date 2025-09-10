package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

// hello devuelve un saludo
func Hello(name string) (string, error) {

	if name == "" {
		return "", errors.New("name cannot be empty")
	}
	//devuelve un saludo que incluye el nomre en un mensaje
	message := fmt.Sprintf(randomFormat(), name)
	return message, nil
}

func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)
	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}

func randomFormat() string {
	fortmats := []string{
		"¡Hola, %v! ¡Bienvenido!",
		"¡Que ¡Bueno verte! %v",
		"¡saludo, %v encantado de conocerte!",
	}
	return fortmats[rand.Intn(len(fortmats))]
}
