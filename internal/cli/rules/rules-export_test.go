package rules

import (
	"path/filepath"
	"testing"

	"github.com/airbnb/rudolph/internal/csv"
	"github.com/airbnb/rudolph/pkg/model/globalrules"
	rudolphrules "github.com/airbnb/rudolph/pkg/model/rules"
	"github.com/airbnb/rudolph/pkg/types"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	awstypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
)

type mockQueryer func(input *awsdynamodb.QueryInput) (*awsdynamodb.QueryOutput, error)

func (m mockQueryer) Query(input *awsdynamodb.QueryInput) (*awsdynamodb.QueryOutput, error) {
	return m(input)
}

// The import command looks columns up by name, so an exported file must use the names it expects.
func Test_runCsvExport_CanBeImported(t *testing.T) {
	item, err := attributevalue.MarshalMap(globalrules.GlobalRuleRow{
		SantaRule: rudolphrules.SantaRule{
			RuleType:   types.RuleTypeTeamID,
			Policy:     types.RulePolicyAllowlist,
			Identifier: "EQHXZ8M8AV",
		},
		Description: "Google",
	})
	assert.NoError(t, err)

	queryer := mockQueryer(func(input *awsdynamodb.QueryInput) (*awsdynamodb.QueryOutput, error) {
		return &awsdynamodb.QueryOutput{Items: []map[string]awstypes.AttributeValue{item}}, nil
	})

	filename := filepath.Join(t.TempDir(), "rules.csv")
	assert.NoError(t, runCsvExport(queryer, filename))

	lines, err := csv.ParseCsvFile(filename)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{
		"identifier":  "EQHXZ8M8AV",
		"type":        "TEAMID",
		"policy":      "ALLOWLIST",
		"custom_msg":  "",
		"description": "Google",
	}, <-lines)
}
