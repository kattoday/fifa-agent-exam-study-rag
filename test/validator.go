package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/types"
)

type TestCase struct {
	Question string
	Expected string
}

func main() {
	kbID := "6TK0QIKNCL"
	region := "us-east-1"
	modelArn := "arn:aws:bedrock:us-east-1::foundation-model/anthropic.claude-3-haiku-20240307-v1:0"

	testCases := []TestCase{
		{"Under the March 2025 regulations, what is the maximum service fee percentage an agent can charge when representing both the engaging entity and the individual?", "10%"},
		{"At what age can a player enter into a representation agreement without parental consent according to the FIFA Guardians transcript?", "guardian"},
		{"What is the specific deadline for a new club to pay training rewards after receiving a payment notification from the FIFA Clearing House?", "30 days"},
		{"Does the 2025 RSTP allow a player to terminate a contract for 'sporting just cause' if they played in fewer than 10% of the club's official matches?", "yes"},
		{"Which new language was added for the exam in the March 2025 update to Article 8.3 of the Exam Rules?", "German"},
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	client := bedrockagentruntime.NewFromConfig(cfg)

	fmt.Println("🚀 Starting FIFA RAG Index Validation Suite...")
	fmt.Println("------------------------------------------")

	for i, tc := range testCases {
		fmt.Printf("Test %d: %s\n", i+1, tc.Question)

		// Fix: Using KnowledgeBaseRetrieveAndGenerateConfiguration and correct field mapping
		input := &bedrockagentruntime.RetrieveAndGenerateInput{
			Input: &types.RetrieveAndGenerateInput{
				Text: &tc.Question,
			},
			RetrieveAndGenerateConfiguration: &types.RetrieveAndGenerateConfiguration{
				Type: types.RetrieveAndGenerateTypeKnowledgeBase,
				KnowledgeBaseConfiguration: &types.KnowledgeBaseRetrieveAndGenerateConfiguration{
					KnowledgeBaseId: &kbID,
					ModelArn:        &modelArn,
				},
			},
		}

		resp, err := client.RetrieveAndGenerate(context.TODO(), input)
		if err != nil {
			fmt.Printf("❌ API Error: %v\n", err)
			continue
		}

		answer := *resp.Output.Text
		fmt.Printf("💡 Answer: %s\n", answer)

		if strings.Contains(strings.ToLower(answer), strings.ToLower(tc.Expected)) {
			fmt.Println("✅ ASSERTION PASSED")
		} else {
			fmt.Printf("⚠️  ASSERTION FAILED: Expected to find '%s'\n", tc.Expected)
		}
		fmt.Println("------------------------------------------")
	}
}

