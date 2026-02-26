package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/types"
)

func main() {
	kbID := "6TK0QIKNCL"
	region := "us-east-1"
	modelArn := "arn:aws:bedrock:us-east-1::foundation-model/anthropic.claude-3-haiku-20240307-v1:0"

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	client := bedrockagentruntime.NewFromConfig(cfg)
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("⚽ FIFA Regulations RAG Assistant (CLI Mode)")
	fmt.Println("Type 'exit' to quit. Ask anything about the 2025/2026 rules.")
	fmt.Println("----------------------------------------------------------")

	for {
		fmt.Print("\n🤔 Your Question: ")
		query, _ := reader.ReadString('\n')
		query = strings.TrimSpace(query)

		if strings.ToLower(query) == "exit" {
			fmt.Println("👋 Closing assistant. Don't forget to terraform destroy!")
			break
		}

		input := &bedrockagentruntime.RetrieveAndGenerateInput{
			Input: &types.RetrieveAndGenerateInput{
				Text: &query,
			},
			RetrieveAndGenerateConfiguration: &bedrockagentruntime.RetrieveAndGenerateConfiguration{
				Type: types.RetrieveAndGenerateTypeKnowledgeBase,
				KnowledgeBaseConfiguration: &types.KnowledgeBaseRetrieveAndGenerateConfiguration{
					KnowledgeBaseId: &kbID,
					ModelArn:        &modelArn,
				},
			},
		}

		resp, err := client.RetrieveAndGenerate(context.TODO(), input)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("\n💡 Answer: %s\n", *resp.Output.Text)
		fmt.Println("----------------------------------------------------------")
	}
}

