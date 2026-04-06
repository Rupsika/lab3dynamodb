const AWS = require("aws-sdk");
AWS.config.update({ region: "us-east-1" });

const dynamodb = new AWS.DynamoDB();

const params = {
  TableName: "Students",
};

dynamodb.deleteTable(params, (err, data) => {
  if (err) console.log(err);
  else console.log("Table Deleted:", data);
});