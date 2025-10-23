package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/PullRequestInc/go-gpt3"
	"github.com/spf13/viper"
)

func main() {
	viper.SetConfigFile(".env")
	viper.ReadInConfig()
	apiKey := viper.GetString("API_KEY")
	if apiKey == ""{
		panic("Missing API Key")
	}
	ctx := context.Background()
	client := gpt3.NewClient(apiKey)

	fileBytes, err := os.ReadFile("./input_with_code.txt")
	if err != nil {
		panic(err)
	}

	msgPrefix := "give me a short list of libraries that are used in the code \n ```python\n"
	msgSuffix := "\n```"
	msg := msgPrefix + string(fileBytes) + msgSuffix

	outputBuilder := strings.Builder{}
	err = client.CompletionStreamWithEngine(ctx, gpt3.TextDavinci003Engine, gpt3.CompletionRequest{
		Prompt: []string{msg},
		MaxTokens: gpt3.IntPtr(300),
		Temperature: gpt3.Float32Ptr(0),
	}, func(cr *gpt3.CompletionResponse) {
		fmt.Println(cr.Choices[0].Text)
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(13)
	}
	if err != nil {
		log.Fatal(err)
	}
	output := strings.TrimSpace(outputBuilder.String())
	err = os.WriteFile("./output.txt", []byte(output), os.ModePerm)
	if err != nil {
		panic(err)
	}
}