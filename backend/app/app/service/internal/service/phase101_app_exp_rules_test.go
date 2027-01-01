package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

func TestExperimentRules_Phase101(t *testing.T) {
	// matchCondition across all operators
	require.True(t, matchCondition(audienceCondition{Field: "locale", Op: "eq", Value: "en"}, context.Background(), "en"))
	require.True(t, matchCondition(audienceCondition{Field: "locale", Op: "ne", Value: "zh"}, context.Background(), "en"))
	require.True(t, matchCondition(audienceCondition{Field: "locale", Op: "contains", Value: "en"}, context.Background(), "en-US"))
	require.True(t, matchCondition(audienceCondition{Field: "locale", Op: "exists"}, context.Background(), "en"))
	require.False(t, matchCondition(audienceCondition{Field: "locale", Op: "bogus"}, context.Background(), "en"))

	// matchConditions invalid/empty/valid
	require.False(t, matchConditions("not-json", context.Background(), "en"))
	require.False(t, matchConditions("[]", context.Background(), "en"))
	require.True(t, matchConditions(`[{"field":"locale","op":"eq","value":"en"}]`, context.Background(), "en"))

	// assignVariant RULE mode (hit + fallback to weight + nil)
	exp := &contentV1.Experiment{
		AssignmentType: contentV1.Experiment_ASSIGNMENT_TYPE_RULE.Enum(),
		Variants: []*contentV1.ExperimentVariant{
			{Name: trans.Ptr("en-rule"), Weight: trans.Ptr(int32(0)), Conditions: trans.Ptr(`[{"field":"locale","op":"eq","value":"en"}]`)},
			{Name: trans.Ptr("default-w"), Weight: trans.Ptr(int32(100))},
		},
	}
	vEn := assignVariant(exp, 50, context.Background(), "en")
	require.NotNil(t, vEn)
	require.Equal(t, "en-rule", vEn.GetName())
	vFr := assignVariant(exp, 50, context.Background(), "fr")
	require.NotNil(t, vFr)
	require.Equal(t, "default-w", vFr.GetName())
	require.Nil(t, assignVariant(&contentV1.Experiment{}, 50, context.Background(), "en"))

	// visitorBucket range [0, 99]
	b := visitorBucket("1:abc")
	require.GreaterOrEqual(t, b, 0)
	require.Less(t, b, 100)
}
