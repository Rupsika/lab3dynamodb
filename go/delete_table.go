package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		fmt.Println("Config error:", err)
		return
	}

	client := dynamodb.NewFromConfig(cfg)

	_, err = client.DeleteTable(context.TODO(), &dynamodb.DeleteTableInput{
		TableName: awsString("Students"),
	})

	if err != nil {
		fmt.Println("Delete Error:", err)
		return
	}

	fmt.Println("Table Deleted Successfully")
}

func awsString(s string) *string {
	return &s
}
