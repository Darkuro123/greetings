# Saludos en go

este paquete proporciona una forma simple para obtener saludos personalizados en go.

## Instalacion
Ejecuta le sigueinte coamndo para instalar el paquete: 
```bash
go get -u github.com/Darkuro123/greetings
```

import (
	"fmt"
	"log"

	"github.com/Darkuro123/greetings"
)
## Uso

```go
package main

import (
	"fmt"
	"github.com/Darkuro123/greetings"
)
func main() {

	message, err := greetings.Hello("alex")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)

}
```
Este ejemplo importa el paquete github.com/Darkuro123/greetings y llama a la funcion Hello con esaludo personalizado. si ocurre un error, se imprime un mensaje de error.