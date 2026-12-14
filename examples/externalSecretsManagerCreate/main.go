package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/fivetran/go-fivetran"
	externalsecretsmanagers "github.com/fivetran/go-fivetran/external_secrets_managers"
)

func main() {
	apiKey := os.Getenv("FIVETRAN_APIKEY")
	apiSecret := os.Getenv("FIVETRAN_APISECRET")
	fivetran.Debug(true)

	client := fivetran.New(apiKey, apiSecret)

	// For AWS, the external ID in the IAM role trust policy is the Fivetran account ID.
	account, err := client.AccountInfo().Do(context.Background())
	if err != nil {
		fmt.Printf("%+v\n", account)
		log.Fatal(err)
	}
	fmt.Printf("Add external ID %s to the IAM role trust policy\n", account.Data.AccountId)

	config := (&externalsecretsmanagers.ExternalSecretsManagerConfig{}).
		RoleArn("arn:aws:iam::123456789012:role/FivetranRole")

	created, err := client.NewExternalSecretsManagerCreate().
		Type("AWS_SECRET_MANAGER").
		Name("My AWS Secrets Manager").
		IsHybridDeployment(false).
		Config(config).
		Do(context.Background())
	if err != nil {
		fmt.Printf("%+v\n", created)
		log.Fatal(err)
	}

	fmt.Printf("ESM %s created\n", created.Data.Id)

	entities, err := client.NewExternalSecretsManagerEntitiesList().
		EsmId(created.Data.Id).
		Do(context.Background())
	if err != nil {
		fmt.Printf("%+v\n", entities)
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", entities)
}
