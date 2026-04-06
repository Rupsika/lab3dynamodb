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

	// Insert item first
	_, err = client.PutItem(context.TODO(), &dynamodb.PutItemInput{
		TableName: awsString("Students"),
		Item: map[string]types.AttributeValue{
			"ID":   &types.AttributeValueMemberS{Value: "1"},
			"Name": &types.AttributeValueMemberS{Value: "Initial"},
		},
	})

	if err != nil {
		fmt.Println("Insert Error:", err)
		return
	}

	// Update item
	_, err = client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
		TableName: awsString("Students"),
		Key: map[string]types.AttributeValue{
			"ID": &types.AttributeValueMemberS{Value: "1"},
		},
		UpdateExpression: awsString("SET #nm = :name"),
		ExpressionAttributeNames: map[string]string{
			"#nm": "Name",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":name": &types.AttributeValueMemberS{Value: "Rupsika"},
		},
	})

	if err != nil {
		fmt.Println("Update Error:", err)
		return
	}

	fmt.Println("Item Updated Successfully")
}

func awsString(s string) *string {
	return &s
}