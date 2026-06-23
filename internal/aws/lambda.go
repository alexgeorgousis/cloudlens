package aws

import (
	"context"
	"fmt"
	"strconv"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/rs/zerolog/log"
)

func GetAllLambdaFunctions(cfg awsV2.Config) ([]LambdaResp, error) {
	responseA := []LambdaResp{}
	lambdaServ := lambda.NewFromConfig(cfg)

	localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
	if err != nil {
		fmt.Println("Error loading local timezone:", err)
		return nil, err
	}
	loc, _ := time.LoadLocation(localZone)

	// ListFunctions returns at most 50 functions per page, so paginate to get them all.
	paginator := lambda.NewListFunctionsPaginator(lambdaServ, &lambda.ListFunctionsInput{})
	for paginator.HasMorePages() {
		response, err := paginator.NextPage(context.Background())
		if err != nil {
			log.Info().Msg(fmt.Sprintf("Error getting Lambda functions : %v", err))
			return nil, err
		}
		for _, r := range response.Functions {
			lastModTime, err := time.Parse("2006-01-02T15:04:05.999-0700", awsV2.ToString(r.LastModified))
			if err != nil {
				log.Info().Msg(fmt.Sprintf("error in converting 8601 %v", err))
				continue
			}
			t := lastModTime.In(loc)
			lr := LambdaResp{
				FunctionName: awsV2.ToString(r.FunctionName),
				Description:  awsV2.ToString(r.Description),
				Role:         awsV2.ToString(r.Role),
				FunctionArn:  awsV2.ToString(r.FunctionArn),
				CodeSize:     strconv.Itoa(int(r.CodeSize)),
				LastModified: t.Format("Mon Jan _2 15:04:05 2006"),
			}
			responseA = append(responseA, lr)
		}
	}
	return responseA, nil
}
