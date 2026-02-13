package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)



import (
	"context"
	"log"
	"github.com/joho/godotenv"
)


func main(){

	ctx:= context.Background()

	error:= godotenv.Load()
	if error != nil {

		log.Fatal("Error al cargar .env")
	}

	apikey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("Variable API KEY ES NULL")
	}

	client, err := genai.NewClient(ctx,option.WithAPIKey(apikey))
	if err != nil{
		log.Fatal(err)
	}


	//Esta parte es para listar las versiones que tenemos disponibles con nuestra version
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
	}
}