package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error al cargar el archivo .env")
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("La variable de entorno GEMINI_API_KEY está vacía")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	/*
		fmt.Println("Buscando modelos disponibles...")
		iter := client.ListModels(ctx)
		for {
			m, err := iter.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println("- ", m.Name)
		} //fin mostrar versiones gemini
	*/

	//seleccionar modelo a usar
	model := client.GenerativeModel("models/gemini-2.5-flash")

	//escribir prompt
	reader := bufio.NewReader(os.Stdin)
	for true {
		fmt.Println("Escribe algo para Guglu")
		input, _ := reader.ReadString('\n')
		fmt.Println("Analizando tu consulta...")

		//preguntar algo
		resp, err := model.GenerateContent(ctx, genai.Text(input))
		if err != nil {
			log.Fatal(err)
		}
		//fin pregunta

		for _, cand := range resp.Candidates {

			if cand.Content != nil {
				for _, part := range cand.Content.Parts {
					fmt.Println(part)
				}
			}
		}
	}
}
