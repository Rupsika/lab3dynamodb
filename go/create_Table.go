package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		fmt.Println("Config error:", err)
		return
	}

	client := dynamodb.NewFromConfig(cfg)

	_, err = client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
		TableName: awsString("Students"),
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: awsString("ID"),
				KeyType:       types.KeyTypeHash,
			},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: awsString("ID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  awsInt64(5),
			WriteCapacityUnits: awsInt64(5),
		},
	})

	if err != nil {
		fmt.Println("Create Error:", err)
		return
	}

	fmt.Println("Table Created Successfully")
}

func awsString(s string) *string {
	return &s
}

func awsInt64(i int64) *int64 {
	return &i
}