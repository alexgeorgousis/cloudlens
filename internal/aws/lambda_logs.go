package aws

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
)

// logsLookback is how far back to fetch Lambda log events.
const logsLookback = 3 * time.Hour

// GetLambdaLogs fetches recent CloudWatch log events for a Lambda function.
// It returns the events (oldest first) formatted as "timestamp  message".
func GetLambdaLogs(cfg awsV2.Config, functionName string) (string, error) {
	client := cloudwatchlogs.NewFromConfig(cfg)
	logGroup := "/aws/lambda/" + functionName
	startTime := time.Now().Add(-logsLookback).UnixMilli()

	out, err := client.FilterLogEvents(context.Background(), &cloudwatchlogs.FilterLogEventsInput{
		LogGroupName: awsV2.String(logGroup),
		StartTime:    awsV2.Int64(startTime),
		Limit:        awsV2.Int32(1000),
	})
	if err != nil {
		return "", err
	}
	if len(out.Events) == 0 {
		return "", nil
	}

	events := out.Events
	sort.SliceStable(events, func(i, j int) bool {
		return awsV2.ToInt64(events[i].Timestamp) < awsV2.ToInt64(events[j].Timestamp)
	})

	var b strings.Builder
	for _, e := range events {
		ts := time.UnixMilli(awsV2.ToInt64(e.Timestamp)).Format("2006-01-02 15:04:05")
		msg := strings.TrimRight(awsV2.ToString(e.Message), "\n")
		b.WriteString(fmt.Sprintf("%s  %s\n", ts, msg))
	}
	return b.String(), nil
}
