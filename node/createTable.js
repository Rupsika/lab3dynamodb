const AWS = require("aws-sdk");
AWS.config.update({ region: "us-east-1" });

const dynamodb = new AWS.DynamoDB();

const params = {
  TableName: "Students",
  KeySchema: [{ AttributeName: "ID", KeyType: "HASH" }],
  AttributeDefinitions: [{ AttributeName: "ID", AttributeType: "S" }],
  ProvisionedThroughput: {
    ReadCapacityUnits: 5,
    WriteCapacityUnits: 5,
  },
};

dynamodb.createTable(params, (err, data) => {
  if (err) console.log(err);
  else console.log("Table Created:", data);
});