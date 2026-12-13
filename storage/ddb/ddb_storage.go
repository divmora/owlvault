package ddb

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoDBStorage implements the Storage interface for DynamoDB.
type DynamoDBStorage struct {
	svc *dynamodb.Client

	tablePrefix string
}

// NewDynamoDBStorage creates a new instance of DynamoDBStorage.
func NewDynamoDBStorage(region string, tablePrefix string) (*DynamoDBStorage, error) {
	// Initialize DynamoDB client
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), awsconfig.WithRegion(region))
	if err != nil {
		return nil, err
	}
	svc := dynamodb.NewFromConfig(awsCfg)

	return &DynamoDBStorage{
		svc:         svc,
		tablePrefix: tablePrefix,
	}, nil
}

// Store stores the key-value pair with the specified version.
func (d *DynamoDBStorage) Store(keyPath string, contents string, hmac string, kpId string, version int) error {
	kvStoreTableName := d.tablePrefix + "kv_store" // Change to your DynamoDB table name

	// Marshal key-value pair to DynamoDB attribute values
	av, err := attributevalue.MarshalMap(map[string]interface{}{
		"key_path": keyPath,
		"version":  fmt.Sprintf("%019d", version),
		"contents": contents,
		"hmac":     hmac,
		"kp_id":    kpId,
	})
	if err != nil {
		return err
	}

	// Create input for PutItem operation
	input := &dynamodb.PutItemInput{
		TableName: aws.String(kvStoreTableName), // Change to your DynamoDB table name
		Item:      av,
	}

	// Execute PutItem operation
	_, err = d.svc.PutItem(context.Background(), input)
	if err != nil {
		return fmt.Errorf("failed to store item: %v", err)
	}
	return nil
}

// Retrieve retrieves the value for the specified key and version.
func (d *DynamoDBStorage) Retrieve(keyPath string, version int) (string, string, string, error) {
	kvStoreTableName := d.tablePrefix + "kv_store"

	// Create input for GetItem operation
	input := &dynamodb.GetItemInput{
		TableName: aws.String(kvStoreTableName), // Change to your DynamoDB table name
		Key: map[string]types.AttributeValue{
			"key_path": &types.AttributeValueMemberS{Value: keyPath},
			"version":  &types.AttributeValueMemberS{Value: fmt.Sprintf("%019d", version)},
		},
	}

	// Execute GetItem operation
	result, err := d.svc.GetItem(context.Background(), input)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to retrieve item: %v", err)
	}

	// Unmarshal retrieved item
	item := struct {
		Contents string `dynamodbav:"contents"`
		HMAC     string `dynamodbav:"hmac"`
		KPID     string `dynamodbav:"kp_id"`
	}{}
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return "", "", "", fmt.Errorf("failed to unmarshal item: %v", err)
	}

	return item.Contents, item.HMAC, item.KPID, nil
}

// LatestVersion is not applicable for DynamoDB storage
func (d *DynamoDBStorage) LatestVersion(key string) (int, error) {
	kvStoreTableName := d.tablePrefix + "kv_store"

	// Define input for query
	input := &dynamodb.QueryInput{
		TableName:              aws.String(kvStoreTableName), // Change to your DynamoDB table name
		KeyConditionExpression: aws.String("#key_path = :key_path"),
		ExpressionAttributeNames: map[string]string{
			"#key_path": "key_path",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":key_path": &types.AttributeValueMemberS{Value: key},
		},
		ScanIndexForward: aws.Bool(false), // Sort results in descending order
		Limit:            aws.Int32(1),    // Limit to 1 item
	}

	// Execute query
	result, err := d.svc.Query(context.Background(), input)
	if err != nil {
		return 0, fmt.Errorf("failed to query DynamoDB: %v", err)
	}

	// Check if any items were returned
	if len(result.Items) == 0 {
		return 0, nil
	}

	// Unmarshal the version attribute of the first item
	var versionStr string
	if err := attributevalue.Unmarshal(result.Items[0]["version"], &versionStr); err != nil {
		return 0, fmt.Errorf("failed to unmarshal version attribute: %v", err)
	}

	version, err := strconv.Atoi(versionStr)
	if err != nil {
		return -1, err
	}

	return version, err

}

// Migrate is not applicable for DynamoDB storage
func (d *DynamoDBStorage) Migrate() error {
	// Check if the table exists
	kvStoreTableName := d.tablePrefix + "kv_store" // Change to your DynamoDB table name
	exists, err := d.checkTableExists(kvStoreTableName)
	if err != nil {
		return fmt.Errorf("failed to check if table exists: %v", err)
	}
	if !exists {
		// Table does not exist, create it
		if err := d.createKVStoreTable(kvStoreTableName); err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
		fmt.Printf("Table '%s' created successfully\n", kvStoreTableName)
	} else {
		fmt.Printf("Table '%s' already exists\n", kvStoreTableName)
	}

	return nil
}

// checkTableExists checks if the table exists in DynamoDB.
func (d *DynamoDBStorage) checkTableExists(tableName string) (bool, error) {
	// Describe table to check if it exists
	_, err := d.svc.DescribeTable(context.Background(), &dynamodb.DescribeTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		var resourceNotFoundException *types.ResourceNotFoundException
		if errors.As(err, &resourceNotFoundException) {
			return false, nil // Table does not exist
		}
		return false, err // Other error occurred
	}
	return true, nil // Table exists
}

func (d *DynamoDBStorage) createKVStoreTable(tableName string) error {
	// Define table schema
	input := &dynamodb.CreateTableInput{
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("key_path"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("version"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("key_path"),
				KeyType:       types.KeyTypeHash,
			},
			{
				AttributeName: aws.String("version"),
				KeyType:       types.KeyTypeRange,
			},
		},
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5), // Adjust as needed
			WriteCapacityUnits: aws.Int64(5), // Adjust as needed
		},
		TableName: aws.String(tableName),
	}

	// Create table
	_, err := d.svc.CreateTable(context.Background(), input)
	return err
}
