package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/constants"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Cargar el archivo .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error cargando el archivo .env")
	}

	// 2. Obtener la API Key desde el entorno
	apiKey := os.Getenv("DEEPSEEK_API_KEY") // Asegúrate que en tu .env diga DEEPSEEK_API_KEY=tu_llave
	if apiKey == "" {
		log.Fatal("La API Key no está configurada en el .env")
	}

	// 3. Crear el cliente
	client := deepseek.NewClient(apiKey)
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("--- Chat con DeepSeek (Escribe 'salir' para terminar) ---")

	for {
		fmt.Print("\nTu pregunta: ")
		// Leer lo que escribes en la terminal
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "salir" {
			break
		}

		// 4. Configurar la petición
		request := &deepseek.ChatCompletionRequest{
			Model: "deepseek-chat",
			Messages: []deepseek.ChatCompletionMessage{
				{
					Role:    constants.ChatMessageRoleUser,
					Content: input,
				},
			},
		}

		// 5. Enviar y recibir respuesta
		fmt.Println("Pensando...")
		ctx := context.Background()
		response, err := client.CreateChatCompletion(ctx, request)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		// Mostrar respuesta
		fmt.Printf("\nDeepSeek dice: %s\n", response.Choices[0].Message.Content)
	}
}
