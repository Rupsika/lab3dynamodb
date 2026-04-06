const AWS = require("aws-sdk");
AWS.config.update({ region: "us-east-1" });

const docClient = new AWS.DynamoDB.DocumentClient();

const params = {
  TableName: "Students",
  Key: { ID: "1" },
  UpdateExpression: "set #nm = :name",
  ExpressionAttributeNames: {
    "#nm": "Name",
  },
  ExpressionAttributeValues: {
    ":name": "Rupsika",
  },
};

docClient.update(params, (err, data) => {
  if (err) console.log(err);
  else console.log("Updated:", data);
});